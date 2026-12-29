//go:build linux || darwin

package disk

import "syscall"

// Free reads the bytes free for an unprivileged writer on the disk holding dir.
func Free(dir string) (free uint64, known bool, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, false, err
	}
	return uint64(stat.Bavail) * uint64(stat.Bsize), true, nil
}
