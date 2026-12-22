package checksum

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestMD5(t *testing.T) {
	// RFC 1321.
	for in, want := range map[string]string{
		"":               "d41d8cd98f00b204e9800998ecf8427e",
		"message digest": "f96b697d7cb7938d525a2f31aaf161d0",
	} {
		if got, err := MD5(strings.NewReader(in)); err != nil || got != want {
			t.Errorf("MD5(%q) = %s, %v", in, got, err)
		}
		path := filepath.Join(t.TempDir(), "f")
		if err := os.WriteFile(path, []byte(in), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := MD5File(path); err != nil || got != want {
			t.Errorf("MD5File(%q) = %s, %v", in, got, err)
		}
	}
	broken := errors.New("broken")
	if got, err := MD5(iotest.ErrReader(broken)); !errors.Is(err, broken) || got != "" {
		t.Error(got, err)
	}
	if _, err := MD5File(filepath.Join(t.TempDir(), "absent")); !errors.Is(err, fs.ErrNotExist) {
		t.Error(err)
	}
}
