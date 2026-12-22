package ff

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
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
