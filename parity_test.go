package mediahash_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Anastylosis/mediahash/imagephash"
	"github.com/Anastylosis/mediahash/phash"
	"github.com/Anastylosis/mediahash/videophash"
)

// TestParityWithStash compares with phasher, the command Stash's source has for
// printing a file's hash. It needs MEDIAHASH_PHASHER, that program, and
// MEDIAHASH_CLIPS, a folder made by testdata/gen-clips.sh. Both sides use the
// ffmpeg on PATH. See docs/testing.md.
func TestParityWithStash(t *testing.T) {
	phasher, clips := os.Getenv("MEDIAHASH_PHASHER"), os.Getenv("MEDIAHASH_CLIPS")
	if phasher == "" || clips == "" {
		t.Skip("MEDIAHASH_PHASHER and MEDIAHASH_CLIPS not set")
	}
	files, err := filepath.Glob(filepath.Join(clips, "*.*"))
	if err != nil || len(files) < 30 {
		t.Fatalf("%d clips in %s, %v", len(files), clips, err)
	}
	var mu sync.Mutex
	hashed, accurate := 0, 0
	t.Run("clips", func(t *testing.T) {
		for _, file := range files {
			t.Run(filepath.Base(file), func(t *testing.T) {
				t.Parallel()
				out, stashErr := exec.Command(phasher, "-q", file).Output()
				var got phash.Hash
				var err error
				if isImage(file) {
					got, err = new(imagephash.Hasher).File(context.Background(), file)
				} else {
					h := &videophash.Hasher{Workers: 2}
					var r videophash.Result
					r, err = h.File(context.Background(), file)
					if errors.Is(err, videophash.ErrNoDuration) {
						// Stash takes the duration for 0.
						r, err = h.Generate(context.Background(), file, 0)
					}
					got = r.Hash
					mu.Lock()
					if r.AccurateSeek {
						accurate++
					}
					mu.Unlock()
				}
				if stashErr != nil || err != nil {
					if (stashErr == nil) != (err == nil) {
						t.Errorf("Stash: %q, %v; here: %s, %v", out, stashErr, got.Hex(), err)
					}
					return
				}
				want, err := phash.Parse(strings.TrimSpace(string(out)))
				if err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("Stash %s, here %s, distance %d", want.Hex(), got.Hex(), phash.Distance(got, want))
				}
				mu.Lock()
				hashed++
				mu.Unlock()
			})
		}
	})
	t.Logf("%d of %d files hashed, %d with the accurate seek", hashed, len(files), accurate)
	if hashed < 25 || accurate == 0 {
		t.Error("too few files hashed to prove anything")
	}
}

func isImage(file string) bool {
	switch filepath.Ext(file) {
	case ".jpg", ".png", ".gif", ".bmp", ".avif":
		return true
	}
	return false
}
