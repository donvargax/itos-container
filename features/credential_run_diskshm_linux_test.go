package features

import "golang.org/x/sys/unix"

func diskShmFilesystem(path string) (int64, error) {
	var stat unix.Statfs_t
	err := unix.Statfs(path, &stat)
	return int64(stat.Type), err
}
