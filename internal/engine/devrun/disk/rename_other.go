//go:build !linux && !darwin

package disk

import "os"

// renameExclusive renames from to to. os.Rename never replaces a folder on Windows, and looks for
// one at the name first elsewhere.
func renameExclusive(from, to string) error { return os.Rename(from, to) }
