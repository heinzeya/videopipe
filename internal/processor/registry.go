package processor

import "github.com/heinzeya/videopipe/pkg/plugin"

type Registry struct {
	processors map[string]plugin.Processor
}

func NewRegistry() *Registry {
	return &Registry{
		processors: make(map[string]plugin.Processor),
	}
}

func (r *Registry) Register(p plugin.Processor) {
	r.processors[p.Name()] = p
}

func (r *Registry) Get(name string) (plugin.Processor, bool) {
	p, ok := r.processors[name]
	return p, ok
}
