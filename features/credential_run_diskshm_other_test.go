//go:build !linux

package features

import "errors"

func diskShmFilesystem(string) (int64, error) {
	return 0, errors.New("filesystem observation is unsupported")
}
