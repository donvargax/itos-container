package disk

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// diskBackedRoot returns a private directory on a filesystem that is not
// memory-backed, so staging tests prove the root's type is not consulted.
func diskBackedRoot(t *testing.T) string {
	t.Helper()
	for _, parent := range []string{".", "/var/tmp", os.TempDir()} {
		root, err := os.MkdirTemp(parent, "credential-root-")
		if err == nil {
			root, err = filepath.Abs(root)
		}
		if err != nil {
			continue
		}
		t.Cleanup(func() { _ = os.RemoveAll(root) })
		var stat unix.Statfs_t
		if unix.Statfs(root, &stat) == nil && int64(stat.Type) != 0x01021994 && int64(stat.Type) != 0x858458f6 {
			return root
		}
	}
	t.Skip("no disk-backed directory is available")
	return ""
}
