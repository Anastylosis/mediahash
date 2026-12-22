// Package oshash computes the hash Stash calls oshash: the OpenSubtitles
// moviehash, with Stash's own rule for files under 64 KiB.
package oshash

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxChunk = 64 * 1024

// ErrTooSmall means a file of 8 bytes or less, which has no oshash.
var ErrTooSmall = errors.New("oshash: a file needs more than 8 bytes")

// ChunkLen is how many bytes Sum needs from each end of a file of this size:
// 64 KiB, or for a smaller file its size rounded down to a multiple of 8.
func ChunkLen(size int64) (int, error) {
	if size <= 8 {
		return 0, ErrTooSmall
	}
	return int(min(size, maxChunk) / 8 * 8), nil
}

// Sum hashes a file from its size and the first and last ChunkLen(size) bytes,
// for callers that read files their own way, such as over a network.
func Sum(size int64, head, tail []byte) (string, error) {
	n, err := ChunkLen(size)
	if err != nil {
		return "", err
	}
	if len(head) != n || len(tail) != n {
		return "", fmt.Errorf("oshash: got %d and %d bytes, need %d from each end", len(head), len(tail), n)
	}
	// Wraps around by design.
	return fmt.Sprintf("%016x", uint64(size)+words(head)+words(tail)), nil
}

// Compute hashes r, which holds size bytes. A size below what r holds gives the
// hash of that much of it, and no error.
func Compute(r io.ReaderAt, size int64) (string, error) {
	n, err := ChunkLen(size)
	if err != nil {
		return "", err
	}
	head, tail := make([]byte, n), make([]byte, n)
	if err := readFull(r, head, 0); err != nil {
		return "", fmt.Errorf("oshash: reading head: %w", err)
	}
	if err := readFull(r, tail, size-int64(n)); err != nil {
		return "", fmt.Errorf("oshash: reading tail: %w", err)
	}
	return Sum(size, head, tail)
}

// FromBytes hashes a file held in memory.
func FromBytes(data []byte) (string, error) {
	n, err := ChunkLen(int64(len(data)))
	if err != nil {
		return "", err
	}
	return Sum(int64(len(data)), data[:n], data[len(data)-n:])
}

// FromFile hashes the file at path.
func FromFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("oshash: %w", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("oshash: %w", err)
	}
	return Compute(f, info.Size())
}

// Parse checks that s is an oshash, 16 hex digits, and gives it in small letters.
func Parse(s string) (string, error) {
	if _, err := hex.DecodeString(s); err != nil || len(s) != 16 {
		return "", fmt.Errorf("oshash: %q is not 16 hex digits", s)
	}
	return strings.ToLower(s), nil
}

func words(b []byte) (sum uint64) {
	for ; len(b) >= 8; b = b[8:] {
		sum += binary.LittleEndian.Uint64(b)
	}
	return sum
}

// readFull takes a full read as success even when it comes with io.EOF, as
// io.ReaderAt allows at the end of a file.
func readFull(r io.ReaderAt, buf []byte, off int64) error {
	n, err := r.ReadAt(buf, off)
	if n == len(buf) {
		return nil
	}
	if err == nil || errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
