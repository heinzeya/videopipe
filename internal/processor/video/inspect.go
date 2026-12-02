package video

import (
	"context"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor/params"
	"github.com/heinzeya/videopipe/pkg/plugin"
)

type Inspect struct{ Runner ffmpeg.Runner }

func (Inspect) Name() string                    { return "video/inspect" }
func (Inspect) Validate(m map[string]any) error { return params.Check(m) }
func (p Inspect) Execute(ctx context.Context, in plugin.Input, m map[string]any) (plugin.Result, error) {
	if err := p.Validate(m); err != nil {
		return plugin.Result{}, err
	}
	meta, err := p.Runner.Probe(ctx, in.Source)
	if err != nil {
		return plugin.Result{}, err
	}
	return plugin.Result{Metadata: map[string]any{"probe": meta, "duration_seconds": meta.DurationSeconds()}}, nil
}
