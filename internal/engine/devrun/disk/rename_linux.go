package disk

import "golang.org/x/sys/unix"

// renameExclusive renames from to to, failing where anything has that name.
func renameExclusive(from, to string) error {
	return unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
}
