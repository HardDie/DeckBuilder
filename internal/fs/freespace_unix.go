//go:build unix

package fs

import (
	"fmt"
	"syscall"
)

// FreeSpace is how many bytes the current user can still write on the disk that holds path.
func FreeSpace(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, fmt.Errorf("free space of %s: %w", path, err)
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil //nolint:gosec // Bsize is a positive block size
}
