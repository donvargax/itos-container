package disk

import "golang.org/x/sys/unix"

// renameExclusive renames from to to, failing where anything has that name.
func renameExclusive(from, to string) error {
	return unix.RenamexNp(from, to, unix.RENAME_EXCL)
}
