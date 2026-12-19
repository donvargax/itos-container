//go:build unix

package features

import "golang.org/x/sys/unix"

// flushDisks writes every dirty block out, so that the journal of a disk is not
// still catching up with a large fixture when a product call's budget runs.
func flushDisks() { unix.Sync() }
