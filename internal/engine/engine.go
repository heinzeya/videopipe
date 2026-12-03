// Package engine executes local workflows with a bounded number of concurrent steps.
package engine

import (
	"context"
	"fmt"
	"github.com/heinzeya/videopipe/internal/workflow"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Registry interface {
	Get(string) (plugin.Processor, bool)
}
type Event struct {
	Step    string
	Status  string
	Attempt int
	Err     error
	Time    time.Time
}
type Options struct {
	Workers    int
	Output     string
	RetryDelay time.Duration
	OnEvent    func(Event)
}
type Result struct {
	Workspace string
	Steps     map[string]plugin.Result
}
type Engine struct{ Registry Registry }
type outcome struct {
	id     string
	result plugin.Result
	err    error
}

func (e Engine) Run(ctx context.Context, w *workflow.Workflow, o Options) (Result, error) {
	result := Result{Steps: map[string]plugin.Result{}}
	if o.Workers < 1 || o.RetryDelay < 0 || e.Registry == nil {
		return result, fmt.Errorf("invalid engine options")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	d, err := workflow.BuildDAG(w)
	if err != nil {
		return result, err
	}
	processors := map[string]plugin.Processor{}
	for _, s := range w.Steps {
		p, ok := e.Registry.Get(s.Uses)
		if !ok {
			return result, fmt.Errorf("step %s: unknown processor %s", s.ID, s.Uses)
		}
		if err := p.Validate(s.With); err != nil {
			return result, fmt.Errorf("step %s: %w", s.ID, err)
		}
		processors[s.ID] = p
	}
	source, err := filepath.Abs(w.Input)
	if err != nil {
		return result, err
	}
	info, err := os.Stat(source)
	if err != nil {
		return result, err
	}
	if !info.Mode().IsRegular() {
		return result, fmt.Errorf("input must be a regular file")
	}
	if o.Output == "" {
		o.Output = "output"
	}
	root, err := filepath.Abs(o.Output)
	if err != nil {
		return result, err
	}
	if err = os.MkdirAll(root, 0755); err != nil {
		return result, err
	}
	result.Workspace, err = os.MkdirTemp(root, "run-")
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan outcome, o.Workers)
	events := make(chan Event)
	emit := func(ev Event) {
		ev.Time = time.Now()
		if o.OnEvent != nil {
			o.OnEvent(ev)
		}
	}
	counts := map[string]int{}
	var ready []string
	for _, s := range w.Steps {
		counts[s.ID] = d.InDegree[s.ID]
		if counts[s.ID] == 0 {
			ready = append(ready, s.ID)
		}
	}
	active := 0
	var first error
	cancelled := ctx.Done()
	for active > 0 || (len(ready) > 0 && first == nil) {
		for active < o.Workers && len(ready) > 0 && first == nil && ctx.Err() == nil {
			id := ready[0]
			ready = ready[1:]
			s := d.Steps[id]
			in := plugin.Input{Source: source, Artifacts: map[string]string{}}
			for _, dep := range s.Needs {
				for k, v := range result.Steps[dep].Artifacts {
					in.Artifacts[dep+"."+k] = v
				}
			}
			if s.Source != "" && s.Source != "input" {
				v, ok := in.Artifacts[s.Source]
				if !ok {
					first = fmt.Errorf("step %s: missing artifact %s", id, s.Source)
					cancel()
					break
				}
				in.Source = v
			}
			active++
			go func(s workflow.Step, p plugin.Processor, in plugin.Input) {
				r, err := execute(ctx, s, p, in, result.Workspace, o.RetryDelay, events)
				done <- outcome{s.ID, r, err}
			}(s, processors[id], in)
		}
		if active == 0 {
			break
		}
		select {
		case ev := <-events:
			emit(ev)
		case r := <-done:
			active--
			if r.err != nil {
				if first == nil {
					first = fmt.Errorf("step %s: %w", r.id, r.err)
					cancel()
				}
			} else {
				result.Steps[r.id] = r.result
				if first == nil {
					for _, child := range d.Dependents[r.id] {
						counts[child]--
						if counts[child] == 0 {
							ready = append(ready, child)
						}
					}
				}
			}
		case <-cancelled:
			if first == nil {
				first = ctx.Err()
			}
			cancelled = nil
			cancel()
		}
	}
	if first == nil {
		first = ctx.Err()
	}
	return result, first
}
func execute(ctx context.Context, s workflow.Step, p plugin.Processor, in plugin.Input, root string, delay time.Duration, events chan<- Event) (plugin.Result, error) {
	var last error
	for attempt := 1; attempt <= s.Retries+1; attempt++ {
		if err := ctx.Err(); err != nil {
			return plugin.Result{}, err
		}
		in.Workspace = filepath.Join(root, s.ID, fmt.Sprintf("attempt-%d", attempt))
		if err := os.MkdirAll(in.Workspace, 0755); err != nil {
			return plugin.Result{}, err
		}
		events <- Event{Step: s.ID, Status: "started", Attempt: attempt}
		r, err := p.Execute(ctx, in, s.With)
		if err == nil {
			err = ctx.Err()
		}
		if err == nil {
			for key, path := range r.Artifacts {
				if key == "" || strings.Contains(key, ".") {
					err = fmt.Errorf("invalid artifact key %q", key)
					break
				}
				if !filepath.IsAbs(path) {
					path = filepath.Join(in.Workspace, path)
				}
				r.Artifacts[key] = path
			}
			if err == nil {
				events <- Event{Step: s.ID, Status: "succeeded", Attempt: attempt}
				return r, nil
			}
		}
		last = err
		status := "failed"
		if ctx.Err() != nil {
			status = "cancelled"
		} else if attempt <= s.Retries {
			status = "retrying"
		}
		events <- Event{Step: s.ID, Status: status, Attempt: attempt, Err: err}
		if status != "retrying" {
			break
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return plugin.Result{}, ctx.Err()
		case <-timer.C:
		}
	}
	return plugin.Result{}, last
}
