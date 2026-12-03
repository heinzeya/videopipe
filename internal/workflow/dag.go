package workflow

import (
	"fmt"
	"regexp"
	"strings"
)

var validID = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

type DAG struct {
	Steps      map[string]Step
	Dependents map[string][]string
	InDegree   map[string]int
	order      []string
}

func Validate(w *Workflow) error { _, err := BuildDAG(w); return err }
func BuildDAG(w *Workflow) (*DAG, error) {
	if w == nil || strings.TrimSpace(w.Name) == "" || strings.TrimSpace(w.Input) == "" || len(w.Steps) == 0 {
		return nil, fmt.Errorf("workflow requires name, input and steps")
	}
	d := &DAG{Steps: map[string]Step{}, Dependents: map[string][]string{}, InDegree: map[string]int{}}
	for _, s := range w.Steps {
		if !validID.MatchString(s.ID) || strings.TrimSpace(s.Uses) == "" || s.Retries < 0 || s.Retries > 100 {
			return nil, fmt.Errorf("invalid step %q (retries must be 0–100)", s.ID)
		}
		if _, ok := d.Steps[s.ID]; ok {
			return nil, fmt.Errorf("duplicate step %q", s.ID)
		}
		d.Steps[s.ID] = s
		d.order = append(d.order, s.ID)
		d.InDegree[s.ID] = 0
	}
	for _, s := range w.Steps {
		seen := map[string]bool{}
		for _, n := range s.Needs {
			if _, ok := d.Steps[n]; !ok || seen[n] || n == s.ID {
				return nil, fmt.Errorf("invalid dependency %q for %q", n, s.ID)
			}
			seen[n] = true
			d.Dependents[n] = append(d.Dependents[n], s.ID)
			d.InDegree[s.ID]++
		}
		if s.Source != "" && s.Source != "input" {
			p := strings.Split(s.Source, ".")
			if len(p) != 2 || !seen[p[0]] || p[1] == "" {
				return nil, fmt.Errorf("step %q source must reference a direct dependency artifact (step.key)", s.ID)
			}
		}
	}
	if _, err := d.ExecutionLevels(); err != nil {
		return nil, err
	}
	return d, nil
}
func (d *DAG) ExecutionLevels() ([][]string, error) {
	counts := map[string]int{}
	var ready []string
	for _, id := range d.order {
		counts[id] = d.InDegree[id]
		if counts[id] == 0 {
			ready = append(ready, id)
		}
	}
	var levels [][]string
	n := 0
	for len(ready) > 0 {
		current := ready
		levels = append(levels, current)
		ready = nil
		for _, id := range current {
			n++
			for _, child := range d.Dependents[id] {
				counts[child]--
				if counts[child] == 0 {
					ready = append(ready, child)
				}
			}
		}
	}
	if n != len(d.Steps) {
		return nil, fmt.Errorf("workflow contains circular dependencies")
	}
	return levels, nil
}
func (d *DAG) TopologicalSort() ([]string, error) {
	levels, err := d.ExecutionLevels()
	var order []string
	for _, l := range levels {
		order = append(order, l...)
	}
	return order, err
}
