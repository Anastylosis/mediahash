// Package videophash computes Stash's 64-bit perceptual hash of a video: 25
// frames from the middle 90%, put together into a 5×5 picture and hashed.
//
// The bits are the same as Stash's, or the package is worthless: every constant,
// ffmpeg argument and float expression mirrors Stash v0.32. ffmpeg itself is the
// caller's, and other builds can decode other pixels. See docs/design.md.
package videophash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/corona10/goimagehash"
	"golang.org/x/image/bmp"

	"github.com/Anastylosis/mediahash/internal/ff"
	"github.com/Anastylosis/mediahash/phash"
)

const (
	screenshotWidth = 160
	columns         = 5
	rows            = 5

	// FrameCount is the number of frames sampled per video.
	FrameCount = columns * rows

	// maxFrameHeight keeps a hostile file from filling the memory. At 160
	// pixels wide no real video comes near.
	maxFrameHeight = 8192
	maxFrameBytes  = screenshotWidth*maxFrameHeight*4 + 1024
)

var (
	// ErrNoFrame means ffmpeg found no picture at a sampled time: the video
	// ends before the file does, or has too few frames. Stash fails too.
	ErrNoFrame = errors.New("no frame at this time")
	// ErrFrameTooLarge means a frame over 51 times as tall as wide.
	ErrFrameTooLarge = errors.New("frame too tall")
)

// FrameError says which of the 25 frames failed, and at what time.
type FrameError struct {
	Index int
	Time  float64
	Err   error
}

func (e *FrameError) Error() string {
	return fmt.Sprintf("videophash: frame %d (t=%v): %v", e.Index, e.Time, e.Err)
}

func (e *FrameError) Unwrap() error { return e.Err }

// Hasher computes hashes. The zero value works with ffmpeg and ffprobe on PATH.
// It holds no state, so one may serve several goroutines.
type Hasher struct {
	// FFmpeg and FFprobe are the programs to run.
	FFmpeg, FFprobe string
	// Workers is how many frames to take at a time, one by default. The hash
	// is the same for any number.
	Workers int
	// OnFrame, when set, is told how many of the 25 frames are done. Calls
	// come one at a time and done never falls.
	OnFrame func(done, total int)
	// FastSeekOnly fails where Stash before v0.32 did, instead of trying a
	// frame again with the accurate seek v0.32 falls back to.
	FastSeekOnly bool
}

// Result is a hash and how it came about.
type Result struct {
	Hash phash.Hash
	// Duration is what the frames were sampled by, in seconds.
	Duration float64
	// AccurateSeek means the fallback of Stash v0.32 was needed. Older
	// versions have no hash for the file.
	AccurateSeek bool
}

// File probes the video's duration and hashes it.
func (h *Hasher) File(ctx context.Context, path string) (Result, error) {
	d, err := h.Duration(ctx, path)
	if err != nil {
		return Result{}, err
	}
	return h.Generate(ctx, path, d)
}

// Generate hashes a video whose duration is known. It must be the value Duration
// returns.
func (h *Hasher) Generate(ctx context.Context, path string, duration float64) (Result, error) {
	if !(duration >= 0) || math.IsInf(duration, 0) {
		return Result{}, fmt.Errorf("videophash: duration %v: %w", duration, ErrNoDuration)
	}
	input, err := ff.Input(path)
	if err != nil {
		return Result{}, fmt.Errorf("videophash: %w", err)
	}
	frames, accurate, err := h.frames(ctx, input, sampleTimes(duration))
	if err != nil {
		return Result{}, err
	}
	hash, err := goimagehash.PerceptionHash(combine(frames))
	if err != nil {
		return Result{}, fmt.Errorf("videophash: hashing: %w", err)
	}
	return Result{Hash: phash.Hash(hash.GetHash()), Duration: duration, AccurateSeek: accurate}, nil
}

// Generate is Hasher.Generate with the ffmpeg at ffmpegPath.
func Generate(ctx context.Context, ffmpegPath, videoPath string, duration float64) (uint64, error) {
	r, err := (&Hasher{FFmpeg: ffmpegPath}).Generate(ctx, videoPath, duration)
	return uint64(r.Hash), err
}

// FromFile is Hasher.File with the given programs.
func FromFile(ctx context.Context, ffmpegPath, ffprobePath, videoPath string) (uint64, error) {
	r, err := (&Hasher{FFmpeg: ffmpegPath, FFprobe: ffprobePath}).File(ctx, videoPath)
	return uint64(r.Hash), err
}

func orDefault(program, name string) string {
	if program == "" {
		return name
	}
	return program
}

// sampleTimes keeps the shape of Stash's expressions, so that the floats round
// the same way.
func sampleTimes(duration float64) []float64 {
	offset := 0.05 * duration
	stepSize := (0.9 * duration) / float64(FrameCount)
	times := make([]float64, FrameCount)
	for i := range times {
		times[i] = offset + (float64(i) * stepSize)
	}
	return times
}

// frameArgs is the command line Stash builds for one frame. The accurate seek
// has -ss after the input. fmt.Sprint formats the time as Stash does.
func frameArgs(input string, t float64, accurate bool) []string {
	args := []string{"-v", "error", "-y"}
	seek := []string{"-ss", fmt.Sprint(t)}
	if accurate {
		args = append(append(args, "-i", input), seek...)
	} else {
		args = append(append(args, seek...), "-i", input)
	}
	return append(args,
		"-frames:v", "1",
		"-vf", fmt.Sprintf("scale=%d:-2", screenshotWidth),
		"-c:v", "bmp",
		"-f", "rawvideo",
		"-")
}

func (h *Hasher) frame(ctx context.Context, input string, t float64, accurate bool) (image.Image, error) {
	out, err := ff.Run(ctx, maxFrameBytes, orDefault(h.FFmpeg, "ffmpeg"), frameArgs(input, t, accurate)...)
	switch {
	case errors.Is(err, ff.ErrTooMuchOutput):
		return nil, ErrFrameTooLarge
	case err != nil:
		return nil, fmt.Errorf("ffmpeg: %w", err)
	case len(out) == 0:
		return nil, ErrNoFrame
	}
	img, err := bmp.Decode(bytes.NewReader(out))
	if err != nil {
		return nil, fmt.Errorf("decoding frame: %w", err)
	}
	if img.Bounds().Dy() > maxFrameHeight {
		return nil, ErrFrameTooLarge
	}
	return img, nil
}

// combine puts the frames on a 5×5 canvas, row by row. The first frame sets the
// size of a cell; one that is larger reaches into the next, as in Stash.
func combine(frames []image.Image) *image.NRGBA {
	width, height := frames[0].Bounds().Dx(), frames[0].Bounds().Dy()
	sprite := image.NewNRGBA(image.Rect(0, 0, width*columns, height*rows))
	for i, frame := range frames {
		at := image.Pt(width*(i%columns), height*(i/columns))
		draw.Draw(sprite, image.Rectangle{Min: at, Max: at.Add(frame.Bounds().Size())}, frame, frame.Bounds().Min, draw.Src)
	}
	return sprite
}
