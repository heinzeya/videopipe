package ffmpeg

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	Position time.Duration
	Frame    int64
	Speed    string
	Done     bool
}
type Runner struct {
	Binary      string
	ProbeBinary string
}

func (r Runner) Run(ctx context.Context, args []string, report func(Progress)) error {
	binary := r.Binary
	if binary == "" {
		binary = "ffmpeg"
	}
	cmd := exec.CommandContext(ctx, binary, append([]string{"-hide_banner", "-nostdin", "-loglevel", "error", "-progress", "pipe:1", "-nostats"}, args...)...)
	var stderr tailBuffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}
	scanErr := readProgress(stdout, report)
	if scanErr != nil {
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if scanErr != nil {
		return scanErr
	}
	if waitErr != nil {
		return fmt.Errorf("ffmpeg: %w: %s", waitErr, stderr.b.String())
	}
	return nil
}
func readProgress(rd io.Reader, report func(Progress)) error {
	s := bufio.NewScanner(rd)
	p := Progress{}
	for s.Scan() {
		k, v, ok := strings.Cut(s.Text(), "=")
		if !ok {
			continue
		}
		switch k {
		case "out_time_us":
			if n, e := strconv.ParseInt(v, 10, 64); e == nil {
				p.Position = time.Duration(n) * time.Microsecond
			}
		case "frame":
			p.Frame, _ = strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		case "speed":
			p.Speed = v
		case "progress":
			p.Done = v == "end"
			if report != nil {
				report(p)
			}
			p = Progress{}
		}
	}
	return s.Err()
}

type tailBuffer struct{ b bytes.Buffer }

func (t *tailBuffer) Write(p []byte) (int, error) {
	n := len(p)
	const limit = 8192
	if n >= limit {
		t.b.Reset()
		t.b.Write(p[n-limit:])
		return n, nil
	}
	if excess := t.b.Len() + n - limit; excess > 0 {
		t.b.Next(excess)
	}
	t.b.Write(p)
	return n, nil
}
