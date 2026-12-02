package ffmpeg

import (
	"strings"
	"testing"
	"time"
)

func TestProgress(t *testing.T) {
	var got []Progress
	e := readProgress(strings.NewReader("frame=12\nout_time_us=1500000\nspeed=2x\nprogress=continue\nframe=20\nprogress=end\n"), func(p Progress) { got = append(got, p) })
	if e != nil || len(got) != 2 || got[0].Position != 1500*time.Millisecond || got[0].Frame != 12 || !got[1].Done {
		t.Fatalf("%+v %v", got, e)
	}
}
