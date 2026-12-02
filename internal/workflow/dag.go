package workflow

import "fmt"

type DAG struct {
	Steps      map[string]Step
	Dependents map[string][]string
	InDegree   map[string]int

	order []string
}

func BuildDAG(wf *Workflow) (*DAG, error) {
	if wf == nil {
		return nil, fmt.Errorf("workflow is nil")
	}

	dag := &DAG{
		Steps:      make(map[string]Step),
		Dependents: make(map[string][]string),
		InDegree:   make(map[string]int),
	}

	// Initialize all nodes.
	for _, step := range wf.Steps {
		if _, exists := dag.Steps[step.ID]; exists {
			return nil, fmt.Errorf(
				"duplicate step ID: %q", step.ID,
			)
		}

		dag.Steps[step.ID] = step
		dag.InDegree[step.ID] = 0
		dag.order = append(dag.order, step.ID)
	}

	// Build dependency edges.
	for _, step := range wf.Steps {
		seen := make(map[string]bool)

		for _, dependency := range step.Needs {
			if _, exists := dag.Steps[dependency]; !exists {
				return nil, fmt.Errorf(
					"unknown dependency: %q",
					dependency,
				)
			}

			if seen[dependency] {
				return nil, fmt.Errorf(
					"duplicate dependency %q in step %q",
					dependency,
					step.ID,
				)
			}

			seen[dependency] = true

			dag.Dependents[dependency] = append(
				dag.Dependents[dependency],
				step.ID,
			)

			dag.InDegree[step.ID]++
		}
	}

	// Detect circular dependencies.
	if _, err := dag.TopologicalSort(); err != nil {
		return nil, err
	}

	return dag, nil
}

func (d *DAG) TopologicalSort() ([]string, error) {
	inDegree := d.copyInDegree()

	queue := make([]string, 0, len(d.Steps))
	result := make([]string, 0, len(d.Steps))

	// Find all steps with no dependencies.
	for _, id := range d.order {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		result = append(result, current)

		for _, dependent := range d.Dependents[current] {
			inDegree[dependent]--

			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(result) != len(d.Steps) {
		return nil, fmt.Errorf(
			"workflow contains circular dependencies",
		)
	}

	return result, nil
}

func (d *DAG) copyInDegree() map[string]int {
	result := make(map[string]int, len(d.InDegree))

	for id, degree := range d.InDegree {
		result[id] = degree
	}

	return result
}

func (d *DAG) ExecutionLevels() ([][]string, error) {
	inDegree := d.copyInDegree()

	var levels [][]string
	var ready []string

	processed := 0

	for _, id := range d.order {
		if inDegree[id] == 0 {
			ready = append(ready, id)
		}
	}

	for len(ready) > 0 {
		currentLevel := ready
		levels = append(levels, currentLevel)

		ready = nil

		for _, id := range currentLevel {
			processed++

			for _, dependent := range d.Dependents[id] {
				inDegree[dependent]--

				if inDegree[dependent] == 0 {
					ready = append(ready, dependent)
				}
			}
		}
	}

	if processed != len(d.Steps) {
		return nil, fmt.Errorf(
			"workflow contains circular dependencies",
		)
	}

	return levels, nil
}
