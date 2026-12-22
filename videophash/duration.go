package videophash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/Anastylosis/mediahash/internal/ff"
)

// ErrNoDuration means the container does not say how long the video is, or says
// zero. Stash takes that for 0 and stores a hash of the first frame 25 times
// over; Generate with a duration of 0 gives the same.
var ErrNoDuration = errors.New("the file gives no duration")

// ProbeError reports what went wrong with ffprobe.
type ProbeError struct {
	Path string
	Err  error
}

func (e *ProbeError) Error() string {
	return fmt.Sprintf("videophash: probing %s: %v", e.Path, e.Err)
}

func (e *ProbeError) Unwrap() error { return e.Err }

// Duration is Hasher.Duration with the ffprobe at ffprobePath.
func Duration(ctx context.Context, ffprobePath, videoPath string) (float64, error) {
	return (&Hasher{FFprobe: ffprobePath}).Duration(ctx, videoPath)
}

// Duration returns the length of the video in seconds as Stash records it: the
// container's, rounded to two decimals. Generate needs this very value; any
// other moves the sampled frames.
func (h *Hasher) Duration(ctx context.Context, path string) (float64, error) {
	fail := func(err error) (float64, error) { return 0, &ProbeError{Path: path, Err: err} }
	input, err := ff.Input(path)
	if err != nil {
		return fail(err)
	}
	out, err := ff.Run(ctx, 1<<20, orDefault(h.FFprobe, "ffprobe"),
		"-v", "error", "-print_format", "json", "-show_format", input)
	if err != nil {
		return fail(err)
	}
	d, err := parseDuration(out)
	if err != nil {
		return fail(err)
	}
	return d, nil
}

func parseDuration(probeJSON []byte) (float64, error) {
	var probe struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(probeJSON, &probe); err != nil {
		return 0, fmt.Errorf("parsing ffprobe output: %w", err)
	}
	d, err := strconv.ParseFloat(probe.Format.Duration, 64)
	d = math.Round(d*100) / 100
	if err != nil || !(d > 0) || math.IsInf(d, 0) {
		return 0, fmt.Errorf("%w (%q)", ErrNoDuration, probe.Format.Duration)
	}
	return d, nil
}
