package configstore

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hglattergotz/glance-go/internal/jsonx"
)

func TestAtomicWriteKeepsSecretsAndOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := Open(path, "")
	body := []byte("{\n  \"openai\": {\"apiKey\": \"sk-test\"},\n  \"google\": {\"apiKey\": \"g-secret\"},\n  \"modules\": {\"calendar\": {\"serviceAccount\": {\"private_key\": \"-----BEGIN-----\\nabc&def\\n-----END-----\\n\"}}}\n}\n")
	node, err := jsonx.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write(node); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "sk-test") || !strings.Contains(text, "g-secret") || !strings.Contains(text, "abc&def") {
		t.Fatalf("secrets changed:\n%s", text)
	}
	if strings.Contains(text, `\u0026`) {
		t.Fatalf("private key was html-escaped:\n%s", text)
	}
	if strings.Contains(text, ".tmp") {
		t.Fatal("temp file was left as the config")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".config-*.tmp"))
	if len(matches) != 0 {
		t.Fatalf("temp files left behind: %v", matches)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if keys := loaded.Keys(); keys[0] != "openai" || keys[1] != "google" {
		t.Fatalf("order %v", keys)
	}
}

func TestConcurrentUpdatesDoNotDropKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store := Open(path, "")
	initial, _ := jsonx.Parse([]byte(`{"a":1}`))
	if err := store.Write(initial); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, key := range []string{"left", "right"} {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			err := store.Update(func(current *jsonx.Node) (*jsonx.Node, error) {
				patch, _ := jsonx.Parse([]byte(`{"` + key + `":true}`))
				return jsonx.Merge(current, patch), nil
			})
			if err != nil {
				t.Error(err)
			}
		}(key)
	}
	wg.Wait()
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.Get("a").Float(); !ok {
		t.Fatal("lost a")
	}
	if v, ok := loaded.Get("left").Bool(); !ok || !v {
		t.Fatal("lost left")
	}
	if v, ok := loaded.Get("right").Bool(); !ok || !v {
		t.Fatal("lost right")
	}
}

func TestSeedExampleOnlyWhenMissing(t *testing.T) {
	dir := t.TempDir()
	example := filepath.Join(dir, "config.example.json")
	if err := os.WriteFile(example, []byte("{\n  \"google\": {\"apiKey\": \"\"}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "data", "config.json")
	store := Open(path, example)
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.Get("google").Get("apiKey").String(); !ok {
		t.Fatal("example was not seeded")
	}
	if err := store.Write(mustParse(t, `{"custom":true}`)); err != nil {
		t.Fatal(err)
	}
	again, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Get("custom").Bool(); !ok {
		t.Fatal("seed overwrote an existing file")
	}
}

func TestLoadMissingWithoutExampleErrors(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "config.json"), "")
	if _, err := store.Load(); err == nil {
		t.Fatal("expected error")
	}
	if got := store.Get(); !got.IsObject() || len(got.Keys()) != 0 {
		t.Fatalf("get should be empty, keys %v", got.Keys())
	}
}

func mustParse(t *testing.T, raw string) *jsonx.Node {
	t.Helper()
	n, err := jsonx.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return n
}
