package engine

import (
	"context"
	"errors"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor"
	"github.com/heinzeya/videopipe/internal/workflow"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type fake struct {
	name string
	run  func(context.Context, plugin.Input) (plugin.Result, error)
}

func (f fake) Name() string                  { return f.name }
func (f fake) Validate(map[string]any) error { return nil }
func (f fake) Execute(c context.Context, i plugin.Input, _ map[string]any) (plugin.Result, error) {
	return f.run(c, i)
}
func setup(t *testing.T) (*processor.Registry, *workflow.Workflow, Options) {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "input")
	if err := os.WriteFile(src, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	return processor.NewRegistry(), &workflow.Workflow{Name: "test", Input: src}, Options{Workers: 2, Output: dir}
}
func reg(t *testing.T, r *processor.Registry, f fake) {
	t.Helper()
	if err := r.Register(f); err != nil {
		t.Fatal(err)
	}
}
func TestParallelDependenciesAndArtifacts(t *testing.T) {
	r, w, o := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	slow := make(chan struct{})
	started := make(chan struct{})
	var active, peak atomic.Int32
	reg(t, r, fake{"slow", func(c context.Context, i plugin.Input) (plugin.Result, error) {
		n := active.Add(1)
		defer active.Add(-1)
		if n > peak.Load() {
			peak.Store(n)
		}
		close(started)
		select {
		case <-slow:
			return plugin.Result{}, nil
		case <-c.Done():
			return plugin.Result{}, c.Err()
		}
	}})
	reg(t, r, fake{"fast", func(c context.Context, i plugin.Input) (plugin.Result, error) {
		select {
		case <-started:
		case <-c.Done():
			return plugin.Result{}, c.Err()
		}
		n := active.Add(1)
		defer active.Add(-1)
		if n > peak.Load() {
			peak.Store(n)
		}
		p := filepath.Join(i.Workspace, "file")
		if err := os.WriteFile(p, []byte("artifact"), 0600); err != nil {
			return plugin.Result{}, err
		}
		return plugin.Result{Artifacts: map[string]string{"video": p}}, nil
	}})
	reg(t, r, fake{"child", func(c context.Context, i plugin.Input) (plugin.Result, error) {
		defer close(slow)
		b, err := os.ReadFile(i.Source)
		if err != nil || string(b) != "artifact" || i.Artifacts["fast.video"] != i.Source {
			return plugin.Result{}, errors.New("bad artifact")
		}
		return plugin.Result{}, nil
	}})
	w.Steps = []workflow.Step{{ID: "slow", Uses: "slow"}, {ID: "fast", Uses: "fast"}, {ID: "child", Uses: "child", Needs: []string{"fast"}, Source: "fast.video"}}
	res, err := (Engine{r}).Run(ctx, w, o)
	if err != nil || len(res.Steps) != 3 || peak.Load() != 2 {
		t.Fatalf("result=%v err=%v peak=%d", res, err, peak.Load())
	}
}
func TestRetries(t *testing.T) {
	r, w, o := setup(t)
	var calls int
	var events []Event
	o.OnEvent = func(e Event) { events = append(events, e) }
	reg(t, r, fake{"retry", func(c context.Context, i plugin.Input) (plugin.Result, error) {
		calls++
		p := filepath.Join(i.Workspace, "file")
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			return plugin.Result{}, errors.New("dirty attempt")
		}
		if err := os.WriteFile(p, []byte("ok"), 0600); err != nil {
			return plugin.Result{}, err
		}
		if calls == 1 {
			return plugin.Result{}, errors.New("transient")
		}
		return plugin.Result{Artifacts: map[string]string{"video": p}}, nil
	}})
	w.Steps = []workflow.Step{{ID: "a", Uses: "retry", Retries: 1}}
	res, err := (Engine{r}).Run(context.Background(), w, o)
	if err != nil || calls != 2 || len(events) != 4 || events[1].Status != "retrying" || filepath.Base(filepath.Dir(res.Steps["a"].Artifacts["video"])) != "attempt-2" {
		t.Fatalf("%v %v %v", res, err, events)
	}
}
func TestCancellationAndFailure(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		t.Run(map[bool]string{true: "cancel", false: "failure"}[cancelled], func(t *testing.T) {
			r, w, o := setup(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			started := make(chan struct{})
			var child atomic.Bool
			reg(t, r, fake{"wait", func(c context.Context, i plugin.Input) (plugin.Result, error) {
				close(started)
				<-c.Done()
				return plugin.Result{}, c.Err()
			}})
			reg(t, r, fake{"fail", func(c context.Context, i plugin.Input) (plugin.Result, error) {
				<-started
				if cancelled {
					cancel()
					return plugin.Result{}, c.Err()
				}
				return plugin.Result{}, errors.New("failure")
			}})
			reg(t, r, fake{"child", func(c context.Context, i plugin.Input) (plugin.Result, error) {
				child.Store(true)
				return plugin.Result{}, nil
			}})
			w.Steps = []workflow.Step{{ID: "a", Uses: "wait"}, {ID: "b", Uses: "fail"}, {ID: "c", Uses: "child", Needs: []string{"b"}}}
			_, err := (Engine{r}).Run(ctx, w, o)
			if err == nil || child.Load() {
				t.Fatalf("err=%v child=%v", err, child.Load())
			}
			if cancelled && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}
func TestRealMedia(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip(err)
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip(err)
	}
	_, w, o := setup(t)
	w.Input += ".mp4"
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=160x120:rate=10", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "2", "-c:v", "libx264", "-threads", "1", "-c:a", "aac", w.Input).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	w.Steps = []workflow.Step{{ID: "inspect", Uses: "video/inspect"}, {ID: "compress", Uses: "video/compress", Needs: []string{"inspect"}}, {ID: "audio", Uses: "audio/extract", Needs: []string{"inspect"}}, {ID: "thumb", Uses: "video/thumbnail", Needs: []string{"compress"}, Source: "compress.video", With: map[string]any{"timestamp": "1", "width": 100}}}
	res, err := (Engine{processor.Builtin(ffmpeg.Runner{})}).Run(context.Background(), w, o)
	if err != nil || len(res.Steps) != 4 {
		t.Fatalf("%v %v", res, err)
	}
	for _, id := range []string{"compress", "audio", "thumb"} {
		for _, p := range res.Steps[id].Artifacts {
			info, err := os.Stat(p)
			if err != nil || info.Size() == 0 {
				t.Fatalf("bad artifact %s: %v", p, err)
			}
		}
	}
}
