// Package imagephash computes the perceptual hash Stash stores for an image.
package imagephash

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"

	"github.com/corona10/goimagehash"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"

	"github.com/Anastylosis/mediahash/internal/ff"
	"github.com/Anastylosis/mediahash/phash"
)

var (
	// ErrFormat means the image is none of the kinds read here, so that only
	// File can hash it, with ffmpeg.
	ErrFormat = errors.New("imagephash: not a gif, jpeg, png, webp, bmp or tiff")
	// ErrTooLarge means more pixels than Hasher.MaxPixels.
	ErrTooLarge = errors.New("imagephash: image too large")
)

// DefaultMaxPixels is about 268 million.
const DefaultMaxPixels = 256 << 20

// Hasher computes hashes. The zero value works, and one may serve several
// goroutines.
type Hasher struct {
	// FFmpeg is the program for what Go cannot read, the one on PATH when empty.
	FFmpeg string
	// MaxPixels is the largest image read, DefaultMaxPixels when 0. A small
	// file can claim any size, and one pixel takes up to 16 bytes of memory.
	MaxPixels int
}

func (h *Hasher) maxPixels() int {
	if h.MaxPixels > 0 {
		return h.MaxPixels
	}
	return DefaultMaxPixels
}

func (h *Hasher) tooLarge(c image.Config) bool {
	return int64(c.Width)*int64(c.Height) > int64(h.maxPixels())
}

// decoders are the ones Stash has built in. Listed here rather than taken from
// image.Decode: any other package in the program can add to that one, and an
// image read another way gives another hash.
var decoders = []struct {
	magic  string
	decode func(io.Reader) (image.Image, error)
	config func(io.Reader) (image.Config, error)
}{
	{"GIF8?a", gif.Decode, gif.DecodeConfig},
	{"\xff\xd8", jpeg.Decode, jpeg.DecodeConfig},
	{"\x89PNG\r\n\x1a\n", png.Decode, png.DecodeConfig},
	{"RIFF????WEBPVP8", webp.Decode, webp.DecodeConfig},
	{"BM????\x00\x00\x00\x00", bmp.Decode, bmp.DecodeConfig},
	{"II\x2A\x00", tiff.Decode, tiff.DecodeConfig},
	{"MM\x00\x2A", tiff.Decode, tiff.DecodeConfig},
}

// Reader hashes the image r holds, or returns ErrFormat for a kind only ffmpeg reads.
func (h *Hasher) Reader(r io.Reader) (phash.Hash, error) {
	br := bufio.NewReader(r)
	var failed error
	for _, d := range decoders {
		head, err := br.Peek(len(d.magic))
		if err != nil && !errors.Is(err, io.EOF) && failed == nil {
			failed = err
		}
		if err != nil || !matches(d.magic, head) {
			continue
		}
		// The size is read first, from a copy that is put back.
		var read bytes.Buffer
		cfg, err := d.config(io.TeeReader(br, &read))
		if err != nil {
			return 0, fmt.Errorf("imagephash: %w", err)
		}
		if h.tooLarge(cfg) {
			return 0, ErrTooLarge
		}
		img, err := d.decode(io.MultiReader(&read, br))
		if err != nil {
			return 0, fmt.Errorf("imagephash: %w", err)
		}
		return hash(img)
	}
	if failed != nil {
		return 0, fmt.Errorf("imagephash: %w", failed)
	}
	return 0, ErrFormat
}

// File hashes the image at path. What Go cannot read, such as avif, goes through
// ffmpeg.
func (h *Hasher) File(ctx context.Context, path string) (phash.Hash, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("imagephash: %w", err)
	}
	defer func() { _ = f.Close() }()
	got, err := h.Reader(f)
	if !errors.Is(err, ErrFormat) {
		return got, err
	}

	ffmpeg := h.FFmpeg
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	input, err := ff.Input(path)
	if err != nil {
		return 0, fmt.Errorf("imagephash: %w", err)
	}
	// A bmp has a header and up to 4 bytes a pixel.
	const header = 2 << 10
	limit := min(h.maxPixels(), (math.MaxInt-header)/4)*4 + header
	out, err := ff.Run(ctx, limit, ffmpeg, ffmpegArgs(input)...)
	switch {
	case errors.Is(err, ff.ErrTooMuchOutput):
		return 0, ErrTooLarge
	case err != nil:
		return 0, fmt.Errorf("imagephash: ffmpeg: %w", err)
	}
	cfg, err := bmp.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		return 0, fmt.Errorf("imagephash: decoding ffmpeg output: %w", err)
	}
	if h.tooLarge(cfg) {
		return 0, ErrTooLarge
	}
	img, err := bmp.Decode(bytes.NewReader(out))
	if err != nil {
		return 0, fmt.Errorf("imagephash: decoding ffmpeg output: %w", err)
	}
	return hash(img)
}

func ffmpegArgs(input string) []string {
	return []string{"-v", "error", "-y", "-ss", "0", "-i", input, "-frames:v", "1", "-c:v", "bmp", "-f", "rawvideo", "-"}
}

func hash(img image.Image) (phash.Hash, error) {
	if img.Bounds().Empty() {
		// goimagehash would hash what the image before it left in memory.
		return 0, errors.New("imagephash: image without pixels")
	}
	h, err := goimagehash.PerceptionHash(img)
	if err != nil {
		return 0, fmt.Errorf("imagephash: %w", err)
	}
	return phash.Hash(h.GetHash()), nil
}

func matches(magic string, head []byte) bool {
	for i, b := range head {
		if magic[i] != b && magic[i] != '?' {
			return false
		}
	}
	return true
}
