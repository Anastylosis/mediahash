package mediahash

import (
	"context"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Anastylosis/mediahash/checksum"
	"github.com/Anastylosis/mediahash/imagephash"
	"github.com/Anastylosis/mediahash/oshash"
	"github.com/Anastylosis/mediahash/videophash"
)

func write(t *testing.T, name string, size int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(strings.Repeat("a", size)), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	path := filepath.Join(t.TempDir(), "clip.mkv")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=duration=3:size=160x120:rate=10", path).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	ctx := context.Background()
	got, err := (&Fingerprinter{VideoMD5: true}).Video(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	osh, _ := oshash.FromFile(path)
	sum, _ := checksum.MD5File(path)
	r, _ := new(videophash.Hasher).File(ctx, path)
	if got.OSHash != osh || got.MD5 != sum || got.PHash == nil || *got.PHash != r.Hash || got.Duration != r.Duration || got.Size == 0 {
		t.Errorf("%+v, want %s %s %+v", got, osh, sum, r)
	}
	if got, _ := new(Fingerprinter).Video(ctx, path); got.MD5 != "" || got.PHash == nil {
		t.Errorf("by default: %+v", got)
	}
}

// What works is there beside the error.
func TestVideo_Partly(t *testing.T) {
	missing := videophash.Hasher{FFmpeg: "no-such-ffmpeg", FFprobe: "no-such-ffprobe"}
	f := &Fingerprinter{VideoHasher: missing, VideoMD5: true}
	got, err := f.Video(context.Background(), write(t, "a.mp4", 100))
	if !errors.Is(err, exec.ErrNotFound) || got.OSHash == "" || got.MD5 == "" || got.PHash != nil || got.Size != 100 {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := exec.LookPath("ffprobe"); err == nil {
		clip := filepath.Join(t.TempDir(), "clip.mkv")
		if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=duration=2:size=160x120:rate=10", clip).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		f := &Fingerprinter{VideoHasher: videophash.Hasher{FFmpeg: "no-such-ffmpeg"}}
		if got, err := f.Video(context.Background(), clip); !errors.Is(err, exec.ErrNotFound) || got.Duration != 2 || got.PHash != nil {
			t.Errorf("no frames: %+v, %v", got, err)
		}
	}
	got, err = f.Video(context.Background(), write(t, "a.mp4", 3))
	if !errors.Is(err, oshash.ErrTooSmall) || !errors.Is(err, exec.ErrNotFound) || got.OSHash != "" || got.MD5 == "" {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(file, image.NewGray(image.Rect(0, 0, 80, 60))), file.Close()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	got, err := new(Fingerprinter).Image(ctx, path)
	sum, _ := checksum.MD5File(path)
	h, _ := new(imagephash.Hasher).File(ctx, path)
	if err != nil || got.MD5 != sum || got.PHash == nil || *got.PHash != h || got.OSHash != "" {
		t.Errorf("%+v, %v", got, err)
	}
	f := &Fingerprinter{ImageHasher: imagephash.Hasher{FFmpeg: "no-such-ffmpeg"}}
	if got, err := f.Image(ctx, write(t, "a.avif", 100)); err == nil || got.MD5 == "" || got.PHash != nil {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestFingerprinter_NoFile(t *testing.T) {
	stopped, stop := context.WithCancel(context.Background())
	stop()
	for _, f := range []func(context.Context, string) (Fingerprints, error){new(Fingerprinter).Video, new(Fingerprinter).Image} {
		if _, err := f(context.Background(), filepath.Join(t.TempDir(), "x")); !errors.Is(err, fs.ErrNotExist) {
			t.Error(err)
		}
		if _, err := f(context.Background(), t.TempDir()); err == nil {
			t.Error("a folder was hashed")
		}
		if got, err := f(stopped, write(t, "a", 100)); !errors.Is(err, context.Canceled) || got != (Fingerprints{}) {
			t.Errorf("%+v, %v", got, err)
		}
	}
	if _, err := md5File(stopped, write(t, "a", 100)); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}
