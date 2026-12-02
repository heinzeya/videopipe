package processor

import (
	"fmt"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"sort"
	"sync"
)

type Registry struct {
	mu         sync.RWMutex
	processors map[string]plugin.Processor
}

func NewRegistry() *Registry { return &Registry{processors: make(map[string]plugin.Processor)} }
func (r *Registry) Register(p plugin.Processor) error {
	if p == nil || p.Name() == "" {
		return fmt.Errorf("processor name required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.processors[p.Name()]; ok {
		return fmt.Errorf("duplicate processor %q", p.Name())
	}
	r.processors[p.Name()] = p
	return nil
}
func (r *Registry) Get(name string) (plugin.Processor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.processors[name]
	return p, ok
}
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.processors))
	for n := range r.processors {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
