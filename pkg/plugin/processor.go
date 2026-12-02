package plugin

import "context"

type Input struct {
	Source    string
	Workspace string
	Artifacts map[string]string
}
type Result struct {
	Artifacts map[string]string
	Metadata  map[string]any
}
type Processor interface {
	Name() string
	Validate(map[string]any) error
	Execute(context.Context, Input, map[string]any) (Result, error)
}
