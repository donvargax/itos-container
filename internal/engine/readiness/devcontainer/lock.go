package devcontainer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const lockBound = 1 << 20

// lockName is where the CLI names the lock file: beside the manifest, with a
// leading dot when the manifest's own name starts with one.
func lockName(manifest string) string {
	name := "devcontainer-lock.json"
	if strings.HasPrefix(filepath.Base(manifest), ".") {
		name = ".devcontainer-lock.json"
	}
	return filepath.Join(filepath.Dir(manifest), name)
}

// readLock follows links as the CLI does. An absent file, a dangling link
// included, is no lock. Anything but a readable regular file of at most 1 MiB
// is a refusal, judged by stat before opening and by fstat after, so a pipe is
// never opened blocking.
func readLock(path string) (*string, port.Failure) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, port.None
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > lockBound {
		return nil, port.DevcontainerLock
	}
	return digestLock(path, info)
}

// digestLock opens the file readLock judged and refuses another one at its path.
func digestLock(path string, info os.FileInfo) (*string, port.Failure) {
	file, err := os.OpenFile(path, os.O_RDONLY|nonblock, 0) // #nosec G304 -- the lock file the CLI names, read-only.
	if err != nil {
		return nil, port.DevcontainerLock
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() || opened.Size() > lockBound {
		return nil, port.DevcontainerLock
	}
	data, err := io.ReadAll(io.LimitReader(file, lockBound+1))
	if err != nil || len(data) > lockBound {
		return nil, port.DevcontainerLock
	}
	sum := sha256.Sum256(data)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	return &digest, port.None
}
