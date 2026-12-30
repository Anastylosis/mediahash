package ff

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func shell(t *testing.T) string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	return sh
}

func TestRun(t *testing.T) {
	sh, ctx := shell(t), context.Background()
	if out, err := Run(ctx, 100, sh, "-c", "echo hi"); err != nil || strings.TrimSpace(string(out)) != "hi" {
		t.Errorf("%q, %v", out, err)
	}
	var exit *exec.ExitError
	if _, err := Run(ctx, 100, sh, "-c", "echo broken >&2; exit 3"); !errors.As(err, &exit) || !strings.Contains(err.Error(), "broken") {
		t.Error(err)
	}
	if _, err := Run(ctx, 1000, sh, "-c", "while :; do echo 0123456789; done"); !errors.Is(err, ErrTooMuchOutput) {
		t.Error(err)
	}
}

// A script that is killed leaves a child behind that holds the output open.
func TestRun_DoesNotWaitForOrphans(t *testing.T) {
	sh := shell(t)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Run(ctx, 100, sh, "-c", "sleep 15; echo late")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error(err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
}

func TestCapped_KeepsTheStart(t *testing.T) {
	c := &capped{limit: 5, drop: true}
	for _, part := range []string{"abc", "defg", "h"} {
		if n, err := c.Write([]byte(part)); n != len(part) || err != nil {
			t.Error(n, err)
		}
	}
	if !bytes.Equal(c.buf.Bytes(), []byte("abcde")) {
		t.Errorf("%q", c.buf.Bytes())
	}
}

func TestInput_KeepsWhatASymlinkMeans(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cleans the path itself")
	}
	dir := t.TempDir()
	for path, content := range map[string]string{"real/a.mp4": "meant", "a.mp4": "other"} {
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Join(filepath.Dir(path), "sub"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "real", "sub"), filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	t.Chdir(dir)
	for _, path := range []string{"link/../a.mp4", dir + "/link/../a.mp4", "./link/../a.mp4"} {
		in, err := Input(path)
		if err != nil || !filepath.IsAbs(in) {
			t.Fatalf("%q, %v", in, err)
		}
		if got, err := os.ReadFile(in); err != nil || string(got) != "meant" {
			t.Errorf("%s reads %q, %v", path, got, err)
		}
	}
}

func TestRun_KeepsTheOutputOfAWrapperWithAChild(t *testing.T) {
	out, err := Run(context.Background(), 100, shell(t), "-c", "sleep 15 & echo done")
	if err != nil || strings.TrimSpace(string(out)) != "done" {
		t.Errorf("%q, %v", out, err)
	}
}
