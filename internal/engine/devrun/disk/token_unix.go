//go:build unix

package disk

import (
	"os"
	"path/filepath"
	"syscall"
)

// openToken opens the source without following a link at its last component and without blocking on
// a named pipe.
func openToken(path string) (*os.File, error) {
	return os.OpenFile(filepath.Clean(path), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
