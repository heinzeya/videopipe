package audio

import (
	"context"
	"fmt"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor/params"
	"github.com/heinzeya/videopipe/pkg/plugin"
)

type Extract struct{ Runner ffmpeg.Runner }

func (Extract) Name() string { return "audio/extract" }
func (Extract) Validate(m map[string]any) error {
	if e := params.Check(m, "format"); e != nil {
		return e
	}
	s, e := params.String(m, "format", "mp3")
	if e != nil {
		return e
	}
	if s != "mp3" && s != "wav" {
		return fmt.Errorf("format must be mp3 or wav")
	}
	return nil
}
func (p Extract) Execute(ctx context.Context, in plugin.Input, m map[string]any) (plugin.Result, error) {
	if e := p.Validate(m); e != nil {
		return plugin.Result{}, e
	}
	s, _ := params.String(m, "format", "mp3")
	out, e := params.Output(in.Workspace, "audio."+s)
	if e != nil {
		return plugin.Result{}, e
	}
	codec := "libmp3lame"
	if s == "wav" {
		codec = "pcm_s16le"
	}
	e = p.Runner.Run(ctx, []string{"-n", "-i", in.Source, "-map", "0:a:0", "-vn", "-c:a", codec, out}, nil)
	if e != nil {
		return plugin.Result{}, e
	}
	return plugin.Result{Artifacts: map[string]string{"audio": out}}, nil
}
