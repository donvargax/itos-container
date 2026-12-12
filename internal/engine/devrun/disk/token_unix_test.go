//go:build unix

package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// These read real files whose permission bits the platform must report as written, which Windows
// does not, so they run where token_unix.go does.

func source(t *testing.T, data string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude-token")
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTokenIsTheSourcesBytesWithoutTheFinalNewlines(t *testing.T) {
	got, err := Files{}.Token(port.Plan{Token: source(t, "abc\ndef\n\n", 0o600)})
	if err != nil || got != "abc\ndef" {
		t.Errorf("Token = %q, %v; want the bytes with the final newlines gone", got, err)
	}
}

func TestTokenRefusesASourceThatCannotGiveOne(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.WriteFile(real, []byte("token"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"missing":          filepath.Join(dir, "absent"),
		"empty":            source(t, "", 0o600),
		"only newlines":    source(t, "\n\n", 0o600),
		"group readable":   source(t, "token", 0o640),
		"too large":        source(t, strings.Repeat("x", 65537), 0o600),
		"a link":           link,
		"a directory":      dir,
		"holds a NUL byte": source(t, "to\x00ken", 0o600),
	}
	for name, path := range cases {
		if got, err := (Files{}).Token(port.Plan{Token: path}); !errors.Is(err, port.ErrToken) || got != "" {
			t.Errorf("%s: Token = %q, %v; want ErrToken", name, got, err)
		}
	}
	if got, err := (Files{}).Token(port.Plan{Token: source(t, strings.Repeat("x", 65536), 0o600)}); err != nil || len(got) != 65536 {
		t.Errorf("a source of exactly 65536 bytes: %d bytes, %v", len(got), err)
	}
}
