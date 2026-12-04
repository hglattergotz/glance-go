package backup

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hglattergotz/glance-go/internal/lockfile"
)

// Restore replaces dbPath with the file at from.
// It refuses while another process holds dataDir/glance.lock, and it removes
// the WAL sidecars so they cannot replay onto the restored file.
func Restore(dataDir, dbPath, from string) error {
	src, err := os.Open(from)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("restore: %s is not a file", from)
	}
	lock, err := lockfile.Acquire(filepath.Join(dataDir, "glance.lock"))
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	defer lock.Close()

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	tmp := dbPath + ".restore.tmp"
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("restore: %w", err)
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("restore: %w", err)
	}
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	if err := os.Rename(tmp, dbPath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}
