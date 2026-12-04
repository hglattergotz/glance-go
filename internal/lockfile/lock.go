// Package lockfile is the exclusive lock serve holds so restore can refuse
// to replace glance.db while a server is running.
package lockfile

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// Acquire takes a non-blocking exclusive lock on path, creating the file.
// The caller keeps the returned file open for as long as the lock should last.
func Acquire(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = f.Close()
		if err == unix.EWOULDBLOCK || err == unix.EAGAIN {
			return nil, fmt.Errorf("server is running")
		}
		return nil, err
	}
	return f, nil
}
