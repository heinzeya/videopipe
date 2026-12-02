package video

import (
	"context"
	"fmt"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor/params"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"strconv"
)

type Compress struct{ Runner ffmpeg.Runner }

func (Compress) Name() string { return "video/compress" }
func (Compress) Validate(m map[string]any) error {
	if e := params.Check(m, "codec", "crf", "preset"); e != nil {
		return e
	}
	codec, e := params.String(m, "codec", "libx264")
	if e != nil {
		return e
	}
	if codec != "libx264" {
		return fmt.Errorf("only libx264 is supported in MVP")
	}
	if _, e = params.Int(m, "crf", 23, 0, 51); e != nil {
		return e
	}
	p, e := params.String(m, "preset", "medium")
	if e != nil {
		return e
	}
	switch p {
	case "ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow":
		return nil
	}
	return fmt.Errorf("unsupported preset %q", p)
}
func (p Compress) Execute(ctx context.Context, in plugin.Input, m map[string]any) (plugin.Result, error) {
	if e := p.Validate(m); e != nil {
		return plugin.Result{}, e
	}
	crf, _ := params.Int(m, "crf", 23, 0, 51)
	preset, _ := params.String(m, "preset", "medium")
	out, e := params.Output(in.Workspace, "compressed.mp4")
	if e != nil {
		return plugin.Result{}, e
	}
	e = p.Runner.Run(ctx, []string{"-n", "-i", in.Source, "-map", "0:v:0", "-map", "0:a:0?", "-c:v", "libx264", "-crf", strconv.Itoa(crf), "-preset", preset, "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart", out}, nil)
	if e != nil {
		return plugin.Result{}, e
	}
	return plugin.Result{Artifacts: map[string]string{"video": out}}, nil
}
