//go:build !unix

package disk

import (
	"os"
	"path/filepath"
)

func openToken(path string) (*os.File, error) { return os.Open(filepath.Clean(path)) }
