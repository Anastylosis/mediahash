// Package ff runs ffmpeg and ffprobe the way Stash does.
package ff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrTooMuchOutput means a program wrote more than the caller allowed.
var ErrTooMuchOutput = errors.New("more output than allowed")

// waitDelay is how long a killed program may keep its output open. A wrapper
// script leaves a child behind that would otherwise block the caller.
const waitDelay = 2 * time.Second

// Input makes a path safe to hand to ffmpeg. Relative ones can look like an
// option ("-a.mp4") or a protocol ("a:b.mp4"); Stash only passes absolute ones.
//
// The path is not cleaned: "link/../a.mp4" is another file than "a.mp4" when link
// is a symlink. Windows cleans every path itself.
func Input(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	if runtime.GOOS == "windows" {
		return filepath.Abs(path)
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return wd + "/" + path, nil
}

// Run returns what the program writes to stdout, at most limit bytes. When ctx
// ends first the error is the context's.
func Run(ctx context.Context, limit int, program string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = waitDelay
	hideWindow(cmd)
	stdout, stderr := &capped{limit: limit}, &capped{limit: 64 << 10, drop: true}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil // the program ended well, a child of a wrapper script lives on
	}
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case stdout.full:
		return nil, ErrTooMuchOutput
	case err != nil:
		if msg := strings.TrimSpace(stderr.buf.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	return stdout.buf.Bytes(), nil
}

// capped is a buffer with a limit. With drop it swallows the rest, without it
// the write fails and stops the program. The buffer is a field because its
// ReadFrom would go around the limit.
type capped struct {
	buf   bytes.Buffer
	limit int
	drop  bool
	full  bool
}

func (c *capped) Write(p []byte) (int, error) {
	left := c.limit - c.buf.Len()
	if len(p) <= left {
		return c.buf.Write(p)
	}
	c.full = true
	if !c.drop {
		return 0, ErrTooMuchOutput
	}
	c.buf.Write(p[:left])
	return len(p), nil
}
