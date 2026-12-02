package processor

import (
	"context"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := Builtin(ffmpeg.Runner{})
	if len(r.Names()) != 4 {
		t.Fatal(r.Names())
	}
	p, _ := r.Get("video/compress")
	if r.Register(p) == nil {
		t.Fatal("duplicate accepted")
	}
	if p.Validate(map[string]any{"crf": 99}) == nil {
		t.Fatal("invalid crf accepted")
	}
}
func TestMediaIntegration(t *testing.T) {
	for _, b := range []string{"ffmpeg", "ffprobe"} {
		if _, e := exec.LookPath(b); e != nil {
			t.Skip(e)
		}
	}
	ctx := context.Background()
	dir := t.TempDir()
	source := filepath.Join(dir, "source.mp4")
	r := ffmpeg.Runner{}
	if e := r.Run(ctx, []string{"-f", "lavfi", "-i", "testsrc2=size=320x240:rate=15", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "2", "-c:v", "libx264", "-c:a", "aac", source}, nil); e != nil {
		t.Fatal(e)
	}
	reg := Builtin(r)
	for _, name := range reg.Names() {
		t.Run(name, func(t *testing.T) {
			p, _ := reg.Get(name)
			res, e := p.Execute(ctx, plugin.Input{Source: source, Workspace: t.TempDir()}, nil)
			if e != nil {
				t.Fatal(e)
			}
			for _, path := range res.Artifacts {
				info, e := os.Stat(path)
				if e != nil || info.Size() == 0 {
					t.Fatalf("invalid output %s: %v", path, e)
				}
			}
			if name == "video/inspect" && res.Metadata["duration_seconds"].(float64) < 1 {
				t.Fatal(res)
			}
		})
	}
}
