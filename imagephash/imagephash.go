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
	// FromFile can hash it, with ffmpeg.
	ErrFormat = errors.New("imagephash: not a gif, jpeg, png, webp, bmp or tiff")
	// ErrTooLarge means more pixels than MaxPixels.
	ErrTooLarge = errors.New("imagephash: image too large")
)

// MaxPixels is the largest image read, about 1 GB in memory. A small file can
// claim any size.
const MaxPixels = 256 << 20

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

// FromReader hashes an image, or returns ErrFormat for a kind only ffmpeg reads.
func FromReader(r io.Reader) (phash.Hash, error) {
	br := bufio.NewReader(r)
	for _, d := range decoders {
		head, err := br.Peek(len(d.magic))
		if err != nil || !matches(d.magic, head) {
			continue
		}
		// The size is read first, from a copy that is put back.
		var read bytes.Buffer
		cfg, err := d.config(io.TeeReader(br, &read))
		if err != nil {
			return 0, fmt.Errorf("imagephash: %w", err)
		}
		if int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
			return 0, ErrTooLarge
		}
		img, err := d.decode(io.MultiReader(&read, br))
		if err != nil {
			return 0, fmt.Errorf("imagephash: %w", err)
		}
		return hash(img)
	}
	return 0, ErrFormat
}

// FromFile hashes the image at path. What Go cannot read, such as avif, goes
// through the ffmpeg at ffmpegPath, or the one on PATH when that is empty.
func FromFile(ctx context.Context, ffmpegPath, path string) (phash.Hash, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("imagephash: %w", err)
	}
	defer func() { _ = f.Close() }()
	h, err := FromReader(f)
	if !errors.Is(err, ErrFormat) {
		return h, err
	}

	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}
	input, err := ff.Input(path)
	if err != nil {
		return 0, fmt.Errorf("imagephash: %w", err)
	}
	out, err := ff.Run(ctx, MaxPixels*4, ffmpegPath, ffmpegArgs(input)...)
	switch {
	case errors.Is(err, ff.ErrTooMuchOutput):
		return 0, ErrTooLarge
	case err != nil:
		return 0, fmt.Errorf("imagephash: ffmpeg: %w", err)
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
