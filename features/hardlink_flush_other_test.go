//go:build !unix

package features

// flushDisks has no whole-disk flush to call here.
func flushDisks() {}
