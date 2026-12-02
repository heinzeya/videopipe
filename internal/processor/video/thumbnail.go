package video

import (
	"context"
	"fmt"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor/params"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"os"
)

type Thumbnail struct{ Runner ffmpeg.Runner }

func (Thumbnail) Name() string { return "video/thumbnail" }
func (Thumbnail) Validate(m map[string]any) error {
	if e := params.Check(m, "timestamp", "width"); e != nil {
		return e
	}
	s, e := params.String(m, "timestamp", "0")
	if e != nil {
		return e
	}
	if e = params.Timestamp(s); e != nil {
		return e
	}
	_, e = params.Int(m, "width", 320, 2, 8192)
	return e
}
func (p Thumbnail) Execute(ctx context.Context, in plugin.Input, m map[string]any) (plugin.Result, error) {
	if e := p.Validate(m); e != nil {
		return plugin.Result{}, e
	}
	s, _ := params.String(m, "timestamp", "0")
	w, _ := params.Int(m, "width", 320, 2, 8192)
	out, e := params.Output(in.Workspace, "thumbnail.jpg")
	if e != nil {
		return plugin.Result{}, e
	}
	e = p.Runner.Run(ctx, []string{"-n", "-ss", s, "-i", in.Source, "-frames:v", "1", "-vf", fmt.Sprintf("scale=%d:-2", w), "-q:v", "2", "-update", "1", out}, nil)
	if e != nil {
		return plugin.Result{}, e
	}
	if _, e = os.Stat(out); e != nil {
		return plugin.Result{}, fmt.Errorf("thumbnail not generated: %w", e)
	}
	return plugin.Result{Artifacts: map[string]string{"thumbnail": out}}, nil
}
