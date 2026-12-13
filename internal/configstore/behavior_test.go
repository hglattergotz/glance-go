package configstore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetSeedsAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := Open(path, "")
	got := store.Get()
	if got == nil || !got.IsObject() {
		t.Fatal("missing config did not seed an object")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"clock"`) || !strings.Contains(string(body), `"recipe"`) {
		t.Fatalf("seed file:\n%s", body)
	}
	clock := got.Get("modules").Get("clock")
	if clock == nil || !clock.IsObject() {
		t.Fatal("clock module was not seeded")
	}
	if store.Path() != path {
		t.Fatalf("path %s", store.Path())
	}
}

func TestLoadRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := Open(path, "")
	if _, err := store.Load(); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
	if got := store.Get(); got == nil || !got.IsObject() {
		t.Fatal("Get panicked on invalid JSON")
	}
}

func TestWriteNilStoresEmptyObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	store := Open(path, "")
	if err := store.Write(nil); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(body)) != "{}" {
		t.Fatalf("body %s", body)
	}
}
