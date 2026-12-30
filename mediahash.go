package mediahash

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Anastylosis/mediahash/checksum"
	"github.com/Anastylosis/mediahash/imagephash"
	"github.com/Anastylosis/mediahash/oshash"
	"github.com/Anastylosis/mediahash/phash"
	"github.com/Anastylosis/mediahash/videophash"
)

// Fingerprints is what Stash keeps to recognise a file. What could not be
// computed, or was not asked for, is empty.
type Fingerprints struct {
	Size   int64
	OSHash string // videos only
	MD5    string
	// PHash is nil when there is none, since 0 is a hash too.
	PHash *phash.Hash
	// Duration is the length of a video in seconds.
	Duration float64
}

// Fingerprinter computes all fingerprints of a file in one call. The zero value
// works with ffmpeg and ffprobe on PATH, and one may serve several goroutines.
type Fingerprinter struct {
	VideoHasher videophash.Hasher
	ImageHasher imagephash.Hasher
	// VideoMD5 adds the MD5 of videos, which reads the whole file. It is a
	// setting in Stash as well. Images always have it.
	VideoMD5 bool
}

// Video gives the oshash and perceptual hash of a video, and its MD5 with
// VideoMD5. With an error, the fingerprints that worked are still there: a broken
// video has an oshash.
func (f *Fingerprinter) Video(ctx context.Context, path string) (Fingerprints, error) {
	out, err := begin(ctx, path)
	if err != nil {
		return out, err
	}
	var errs [3]error
	out.OSHash, errs[0] = oshash.FromFile(path)
	if f.VideoMD5 {
		out.MD5, errs[1] = md5File(ctx, path)
	}
	if out.Duration, errs[2] = f.VideoHasher.Duration(ctx, path); errs[2] == nil {
		var r videophash.Result
		if r, errs[2] = f.VideoHasher.Generate(ctx, path, out.Duration); errs[2] == nil {
			out.PHash = &r.Hash
		}
	}
	return out, errors.Join(errs[:]...)
}

// Image gives the MD5 and perceptual hash of an image. With an error, the one that
// worked is still there.
func (f *Fingerprinter) Image(ctx context.Context, path string) (Fingerprints, error) {
	out, err := begin(ctx, path)
	if err != nil {
		return out, err
	}
	var errs [2]error
	out.MD5, errs[0] = md5File(ctx, path)
	h, err := f.ImageHasher.File(ctx, path)
	if errs[1] = err; err == nil {
		out.PHash = &h
	}
	return out, errors.Join(errs[:]...)
}

func begin(ctx context.Context, path string) (Fingerprints, error) {
	if err := ctx.Err(); err != nil {
		return Fingerprints{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Fingerprints{}, fmt.Errorf("mediahash: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Fingerprints{}, fmt.Errorf("mediahash: %s is not a regular file", path)
	}
	return Fingerprints{Size: info.Size()}, nil
}

func md5File(ctx context.Context, path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("mediahash: %w", err)
	}
	defer func() { _ = file.Close() }()
	return checksum.MD5(untilDone{ctx, file})
}

// untilDone ends a long read when the context does.
type untilDone struct {
	ctx context.Context
	r   io.Reader
}

func (u untilDone) Read(p []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.r.Read(p)
}
