package plugin

import "context"

type Processor interface {
	Name() string

	Validate(params map[string]any) error

	Execute(
		ctx context.Context,
		input Input,
		params map[string]any,
	) (Result, error)
}

type Input struct {
	Source    string
	Workspace string
	Artifacts map[string]string
}

type Result struct {
	Artifacts map[string]string
	Metadata  map[string]any
}
