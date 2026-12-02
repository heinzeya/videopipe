package processor

import (
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor/audio"
	"github.com/heinzeya/videopipe/internal/processor/video"
	"github.com/heinzeya/videopipe/pkg/plugin"
)

func Builtin(runner ffmpeg.Runner) *Registry {
	r := NewRegistry()
	for _, p := range []plugin.Processor{video.Inspect{Runner: runner}, video.Compress{Runner: runner}, video.Thumbnail{Runner: runner}, audio.Extract{Runner: runner}} {
		if e := r.Register(p); e != nil {
			panic(e)
		}
	}
	return r
}
