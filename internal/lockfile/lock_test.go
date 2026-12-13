package lockfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquireIsExclusiveUntilClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glance.lock")
	held, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(path); err == nil || !strings.Contains(err.Error(), "server is running") {
		t.Fatalf("second acquire: %v", err)
	}
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireMissingParent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "glance.lock")
	if _, err := Acquire(path); err == nil {
		t.Fatal("expected an error for a missing parent directory")
	}
}
