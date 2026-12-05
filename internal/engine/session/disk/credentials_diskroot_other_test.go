//go:build !linux

package disk

import "testing"

func diskBackedRoot(t *testing.T) string { return t.TempDir() }
