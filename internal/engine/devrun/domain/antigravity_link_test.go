package domain

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// The link script runs in the workload, which is Linux, so it is run in a real shell there only.
func TestTheLinkReplacesOnlyALinkOrAnEmptyDirectory(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the script is the workload's")
	}
	for name, c := range map[string]struct {
		left     func(link string) error
		kept     string // the file whose bytes stay, below the link's folder
		replaced bool
	}{
		"nothing":            {left: func(string) error { return nil }, replaced: true},
		"an empty directory": {left: func(link string) error { return os.Mkdir(link, 0o700) }, replaced: true},
		"another link":       {left: func(link string) error { return os.Symlink("/nowhere", link) }, replaced: true},
		"a regular file": {
			left: func(link string) error { return os.WriteFile(link, []byte("left"), 0o600) },
			kept: "antigravity-cli",
		},
		"a directory with a file": {
			left: func(link string) error {
				if err := os.Mkdir(link, 0o700); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(link, "a"), []byte("left"), 0o600)
			},
			kept: "antigravity-cli/a",
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			folder := filepath.Join(home, ".gemini")
			link := filepath.Join(folder, "antigravity-cli")
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := c.left(link); err != nil {
				t.Fatal(err)
			}
			command := exec.Command("sh", "-c", antigravityLink)
			command.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
			out, err := command.CombinedOutput()
			if c.replaced {
				if to, read := os.Readlink(link); err != nil || read != nil || to != port.AntigravityTarget {
					t.Errorf("link %q, %v, %v: %s", to, read, err, out)
				}
				return
			}
			if data, read := os.ReadFile(filepath.Join(folder, filepath.FromSlash(c.kept))); err == nil || read != nil || string(data) != "left" {
				t.Errorf("kept %q, %v, check error %v: %s", data, read, err, out)
			}
		})
	}
}
