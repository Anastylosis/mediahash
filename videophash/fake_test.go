package videophash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/image/bmp"

	"github.com/Anastylosis/mediahash/phash"
)

// The test binary stands in for ffmpeg and ffprobe when this is set, so these
// tests need neither. With a duration of 100, frame i is at 5+3.6i seconds.
const fakeEnv = "MEDIAHASH_FAKE"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeEnv); mode != "" {
		fake(mode, os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

func fake(mode string, args []string) {
	if slices.Contains(args, "-show_format") {
		fmt.Printf(`{"format":{"filename":%q,"duration":"100.0"}}`, args[len(args)-1])
		return
	}
	ss, in := slices.Index(args, "-ss"), slices.Index(args, "-i")
	at, _ := strconv.ParseFloat(args[ss+1], 64)
	frame, accurate := int((at-5)/3.6+0.5), ss > in
	height, shade := 90, uint8(0)
	if accurate {
		shade = 40
	}
	switch mode {
	case "slow-from-7":
		if frame >= 7 && !accurate {
			return // ffmpeg ends well without a frame
		}
	case "only-7-slow": // the frames after it would work, and still go slow
		if frame == 7 && !accurate {
			fmt.Fprintln(os.Stderr, "seek failed")
			os.Exit(1)
		}
	case "short":
		if frame >= 20 {
			return
		}
	case "hang":
		time.Sleep(time.Minute)
	case "heights":
		switch frame {
		case 0:
			height = 120
		case 7:
			height = 240
		}
	case "huge":
		height = maxFrameHeight * 2
	}
	img := image.NewRGBA(image.Rect(0, 0, screenshotWidth, height))
	for y := range height {
		for x := range screenshotWidth {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x*frame) + shade, G: uint8(y * (frame + 3)), B: uint8(frame * 10), A: 255})
		}
	}
	var out bytes.Buffer
	_ = bmp.Encode(&out, img)
	_, _ = os.Stdout.Write(out.Bytes())
}

func fakeHasher(t *testing.T, mode string) *Hasher {
	t.Helper()
	t.Setenv(fakeEnv, mode)
	t.Setenv("GORACE", "atexit_sleep_ms=0") // one second per process otherwise
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &Hasher{FFmpeg: self, FFprobe: self}
}

// The hashes come from Stash's own phasher v0.32.1, run on this fake ffmpeg.
func TestHasher_SeekFallback(t *testing.T) {
	for _, tc := range []struct {
		mode     string
		accurate bool
		want     phash.Hash
	}{
		{"plain", false, 0x8c1f1f0f0f0f070f},
		{"slow-from-7", true, 0x8f0f1f0f0f0f030f},
		{"only-7-slow", true, 0x8f0f1f0f0f0f030f},
		{"heights", false, 0x9c1d368f0d8f0d8d},
	} {
		h := fakeHasher(t, tc.mode)
		var first phash.Hash
		for _, workers := range []int{1, 4, 40} {
			h.Workers = workers
			var mu sync.Mutex
			var calls []int
			h.OnFrame = func(done, total int) {
				if !mu.TryLock() {
					t.Error("OnFrame called twice at a time")
					return
				}
				defer mu.Unlock()
				if total != FrameCount {
					t.Errorf("total = %d", total)
				}
				calls = append(calls, done)
			}
			r, err := h.File(context.Background(), "v.mp4")
			if err != nil {
				t.Fatalf("%s, %d workers: %v", tc.mode, workers, err)
			}
			if r.AccurateSeek != tc.accurate || r.Duration != 100 {
				t.Errorf("%s: %+v, want accurate seek %v", tc.mode, r, tc.accurate)
			}
			if first == 0 {
				first = r.Hash
			}
			if r.Hash != first {
				t.Errorf("%s: %d workers give %s, one gives %s", tc.mode, workers, r.Hash.Hex(), first.Hex())
			}
			if len(calls) != FrameCount || !slices.IsSorted(calls) || calls[FrameCount-1] != FrameCount {
				t.Errorf("%s, %d workers: progress %v", tc.mode, workers, calls)
			}
		}
		// Other processors may round one sum the other way.
		if d := phash.Distance(first, tc.want); d > 1 {
			t.Errorf("%s: %s, Stash has %s", tc.mode, first.Hex(), tc.want.Hex())
		}
	}
}

// The first failure decides from where on frames are taken the accurate way.
func TestHasher_FallbackStartsAtTheFailedFrame(t *testing.T) {
	for _, workers := range []int{1, 6} {
		h := fakeHasher(t, "only-7-slow")
		h.Workers = workers
		frames, accurate, err := h.frames(context.Background(), "v.mp4", sampleTimes(100))
		if err != nil || !accurate {
			t.Fatal(accurate, err)
		}
		for i, f := range frames {
			red, _, _, _ := f.At(0, 0).RGBA()
			if got, want := red != 0, i >= 7; got != want {
				t.Errorf("%d workers, frame %d: accurate = %v, want %v", workers, i, got, want)
			}
		}
	}
}

func TestHasher_Errors(t *testing.T) {
	h := fakeHasher(t, "short")
	_, err := h.File(context.Background(), "v.mp4")
	var fe *FrameError
	if !errors.Is(err, ErrNoFrame) || !errors.As(err, &fe) || fe.Index != 20 {
		t.Errorf("no frame: %v", err)
	}

	h = fakeHasher(t, "slow-from-7")
	h.FastSeekOnly = true
	if _, err := h.File(context.Background(), "v.mp4"); !errors.Is(err, ErrNoFrame) || !errors.As(err, &fe) || fe.Index != 7 {
		t.Errorf("fast seek only: %v", err)
	}

	h = fakeHasher(t, "huge")
	if _, err := h.File(context.Background(), "v.mp4"); !errors.Is(err, ErrFrameTooLarge) {
		t.Errorf("huge: %v", err)
	}

	h = fakeHasher(t, "hang")
	h.Workers = 3
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := h.Generate(ctx, "v.mp4", 100); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("hang: %v", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("returned %v after the start", took)
	}

	for _, d := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := h.Generate(context.Background(), "v.mp4", d); !errors.Is(err, ErrNoDuration) {
			t.Errorf("duration %v: %v", d, err)
		}
	}
}

// ffmpeg must never see a relative path: it may look like an option or protocol.
func TestHasher_PathsAreAbsolute(t *testing.T) {
	h := fakeHasher(t, "plain")
	for _, path := range []string{"-dash.mp4", "co:lon.mp4", "concat:a.mp4"} {
		if _, err := h.File(context.Background(), path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		abs, _ := filepath.Abs(path)
		if args := frameArgs(abs, 1, false); !strings.HasSuffix(args[6], path) || !filepath.IsAbs(args[6]) {
			t.Errorf("input = %q", args[6])
		}
	}
}
