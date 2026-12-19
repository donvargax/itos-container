//go:build !linux

package features

import (
	"errors"
	"os"
)

// socketPair has no portable form; the rows that use it are @linux.
func socketPair() (parent, child *os.File, err error) {
	return nil, nil, errors.New("socket pairs are a Linux fixture")
}
