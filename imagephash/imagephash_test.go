package imagephash

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"

	"github.com/Anastylosis/mediahash/phash"
)

// With this set the test binary stands in for ffmpeg.
const fakeEnv = "MEDIAHASH_FAKE"

func TestMain(m *testing.M) {
	if os.Getenv(fakeEnv) != "" {
		img := picture()
		if os.Getenv(fakeEnv) == "alpha" { // 4 bytes a pixel rather than 3
			img.(*image.RGBA).Pix[3] = 254
		}
		_ = bmp.Encode(os.Stdout, img)
		return
	}
	os.Exit(m.Run())
}

func picture() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 200, 120))
	for y := range 120 {
		for x := range 200 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * y / 40), G: uint8(x + y), B: uint8(y * 2), A: 255})
		}
	}
	return img
}

func TestReader_EveryKind(t *testing.T) {
	want, err := hash(picture())
	if err != nil {
		t.Fatal(err)
	}
	for name, encode := range map[string]func(io.Writer) error{
		"png":  func(w io.Writer) error { return png.Encode(w, picture()) },
		"bmp":  func(w io.Writer) error { return bmp.Encode(w, picture()) },
		"tiff": func(w io.Writer) error { return tiff.Encode(w, picture(), nil) },
		"jpeg": func(w io.Writer) error { return jpeg.Encode(w, picture(), &jpeg.Options{Quality: 95}) },
		"gif":  func(w io.Writer) error { return gif.Encode(w, picture(), nil) },
	} {
		var b bytes.Buffer
		if err := encode(&b); err != nil {
			t.Fatal(err)
		}
		got, err := new(Hasher).Reader(&b)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		most := 0
		if name == "jpeg" || name == "gif" {
			most = 8 // they lose colours
		}
		if d := phash.Distance(got, want); d > most {
			t.Errorf("%s: %s, want %s, distance %d", name, got.Hex(), want.Hex(), d)
		}
	}
}

func TestReader_Refuses(t *testing.T) {
	if _, err := new(Hasher).Reader(bytes.NewReader([]byte("no image at all"))); !errors.Is(err, ErrFormat) {
		t.Error(err)
	}
	if _, err := new(Hasher).Reader(bytes.NewReader(nil)); !errors.Is(err, ErrFormat) {
		t.Error(err)
	}
	if _, err := new(Hasher).Reader(bytes.NewReader([]byte("\x89PNG\r\n\x1a\nrubbish"))); err == nil || errors.Is(err, ErrFormat) {
		t.Error(err)
	}
	var b bytes.Buffer
	if err := bmp.Encode(&b, picture()); err != nil {
		t.Fatal(err)
	}
	huge := b.Bytes()
	binary.LittleEndian.PutUint32(huge[18:], 60000)
	binary.LittleEndian.PutUint32(huge[22:], 60000)
	if _, err := new(Hasher).Reader(bytes.NewReader(huge)); !errors.Is(err, ErrTooLarge) {
		t.Error(err)
	}
}

func TestFile_ThroughFFmpeg(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.avif")
	if err := os.WriteFile(path, []byte("\x00\x00\x00\x1cftypavif"), 0o600); err != nil {
		t.Fatal(err)
	}
	want, _ := hash(picture())
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeEnv, "1")
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	if got, err := (&Hasher{FFmpeg: self}).File(context.Background(), path); err != nil || got != want {
		t.Errorf("%s, %v, want %s", got.Hex(), err, want.Hex())
	}
	for _, kind := range []string{"opaque", "alpha"} {
		t.Setenv(fakeEnv, kind)
		for most, want := range map[int]error{200 * 120: nil, 200*120 - 1: ErrTooLarge, math.MaxInt: nil} {
			if _, err := (&Hasher{FFmpeg: self, MaxPixels: most}).File(context.Background(), path); !errors.Is(err, want) {
				t.Errorf("%s, MaxPixels %d: %v, want %v", kind, most, err, want)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (&Hasher{FFmpeg: self}).File(ctx, path); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	if _, err := (&Hasher{FFmpeg: self}).File(context.Background(), path+"x"); !errors.Is(err, os.ErrNotExist) {
		t.Error(err)
	}
}

func TestReader_NoPixels(t *testing.T) {
	var b bytes.Buffer
	if err := bmp.Encode(&b, picture()); err != nil {
		t.Fatal(err)
	}
	for _, at := range []int{18, 22} { // width, height
		img := bytes.Clone(b.Bytes())
		binary.LittleEndian.PutUint32(img[at:], 0)
		if got, err := new(Hasher).Reader(bytes.NewReader(img)); err == nil {
			t.Errorf("an image without pixels has the hash %s", got.Hex())
		}
	}
}

func TestReader_ReadError(t *testing.T) {
	broken := errors.New("connection reset")
	for _, start := range []string{"", "\x89PNG"} {
		r := io.MultiReader(bytes.NewReader([]byte(start)), iotest.ErrReader(broken))
		if _, err := new(Hasher).Reader(r); !errors.Is(err, broken) || errors.Is(err, ErrFormat) {
			t.Errorf("after %q: %v", start, err)
		}
	}
}
