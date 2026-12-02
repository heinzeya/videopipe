package workflow

import (
	"fmt"
	"regexp"
	"strings"
)

var stepIDPattern = regexp.MustCompile(
	`^[a-zA-Z][a-zA-Z0-9_-]*$`,
)

func Validate(wf *Workflow) error {
	if wf == nil {
		return fmt.Errorf("workflow is nil")
	}

	if strings.TrimSpace(wf.Name) == "" {
		return fmt.Errorf("workflow name is required")
	}

	if strings.TrimSpace(wf.Input) == "" {
		return fmt.Errorf("workflow input is required")
	}

	if len(wf.Steps) == 0 {
		return fmt.Errorf(
			"workflow must contain at least one step",
		)
	}

	ids := make(map[string]bool)

	// First pass: validate individual steps.
	for i, step := range wf.Steps {
		if err := validateStep(step, i); err != nil {
			return err
		}

		if ids[step.ID] {
			return fmt.Errorf(
				"duplicate step ID: %q", step.ID,
			)
		}

		ids[step.ID] = true
	}

	// Second pass: validate dependencies.
	for _, step := range wf.Steps {
		seen := make(map[string]bool)

		for _, dependency := range step.Needs {
			if dependency == step.ID {
				return fmt.Errorf(
					"step %q depends on itself",
					step.ID,
				)
			}

			if !ids[dependency] {
				return fmt.Errorf(
					"step %q depends on unknown step %q",
					step.ID,
					dependency,
				)
			}

			if seen[dependency] {
				return fmt.Errorf(
					"step %q has duplicate dependency %q",
					step.ID,
					dependency,
				)
			}

			seen[dependency] = true
		}
	}

	// Check for circular dependencies.
	_, err := BuildDAG(wf)

	return err
}

func validateStep(step Step, index int) error {
	if !stepIDPattern.MatchString(step.ID) {
		return fmt.Errorf(
			"step %d has invalid ID %q",
			index+1,
			step.ID,
		)
	}

	if strings.TrimSpace(step.Uses) == "" {
		return fmt.Errorf(
			"step %q: processor is required",
			step.ID,
		)
	}

	if step.Retries < 0 {
		return fmt.Errorf(
			"step %q: retries cannot be negative",
			step.ID,
		)
	}

	return nil
}
