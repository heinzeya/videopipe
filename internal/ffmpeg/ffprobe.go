package ffmpeg

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

type Stream struct {
	Index     int    `json:"index"`
	CodecName string `json:"codec_name"`
	CodecType string `json:"codec_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	FrameRate string `json:"avg_frame_rate"`
}
type Format struct {
	Duration string `json:"duration"`
	Size     string `json:"size"`
	BitRate  string `json:"bit_rate"`
	Name     string `json:"format_name"`
}
type Metadata struct {
	Streams []Stream `json:"streams"`
	Format  Format   `json:"format"`
}

func (m Metadata) DurationSeconds() float64 {
	v, _ := strconv.ParseFloat(m.Format.Duration, 64)
	return v
}
func (r Runner) Probe(ctx context.Context, source string) (Metadata, error) {
	var m Metadata
	b := r.ProbeBinary
	if b == "" {
		b = "ffprobe"
	}
	cmd := exec.CommandContext(ctx, b, "-v", "error", "-show_format", "-show_streams", "-of", "json", "-i", source)
	var stderr tailBuffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return m, ctx.Err()
	}
	if err != nil {
		return m, fmt.Errorf("ffprobe: %w: %s", err, stderr.b.String())
	}
	if err = json.Unmarshal(out, &m); err != nil {
		return m, fmt.Errorf("decode ffprobe: %w", err)
	}
	return m, nil
}
