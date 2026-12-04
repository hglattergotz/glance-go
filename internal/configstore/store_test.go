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

func TestEmptyDataDirFirstConfigHasClock(t *testing.T) {
	dir := t.TempDir()
	store := Open(filepath.Join(dir, "config.json"), "")
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	enabled, ok := loaded.Get("modules").Get("clock").Get("enabled").Bool()
	if !ok || !enabled {
		t.Fatal("modules.clock.enabled")
	}
	for _, id := range []string{"weather", "calendar", "slideshow", "recipe"} {
		on, ok := loaded.Get("modules").Get(id).Get("enabled").Bool()
		if !ok || !on {
			t.Fatalf("modules.%s.enabled", id)
		}
	}
	raw, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"clock"`) {
		t.Fatalf("config.json was not written:\n%s", raw)
	}
	format, _ := loaded.Get("modules").Get("clock").Get("timeFormat").String()
	if format != "12h" {
		t.Fatalf("timeFormat %q", format)
	}
}

func TestEmptyObjectGainsModulesWithoutWipingSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := "{\n  \"google\": {\"apiKey\": \"keep-me\"},\n  \"modules\": {\"clock\": {\"timeFormat\": \"24h\", \"enabled\": false}}\n}\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	store := Open(path, "")
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	key, _ := loaded.Get("google").Get("apiKey").String()
	if key != "keep-me" {
		t.Fatalf("apiKey %q", key)
	}
	format, _ := loaded.Get("modules").Get("clock").Get("timeFormat").String()
	if format != "24h" {
		t.Fatalf("timeFormat %q", format)
	}
	enabled, ok := loaded.Get("modules").Get("clock").Get("enabled").Bool()
	if !ok || enabled {
		t.Fatal("clock.enabled was replaced")
	}
	for _, id := range []string{"weather", "calendar", "slideshow", "recipe"} {
		on, ok := loaded.Get("modules").Get(id).Get("enabled").Bool()
		if !ok || !on {
			t.Fatalf("modules.%s was not added", id)
		}
	}
	city, _ := loaded.Get("modules").Get("weather").Get("location").Get("city").String()
	if city != "Your City" {
		t.Fatalf("weather city %q", city)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "keep-me") || !strings.Contains(string(raw), "24h") {
		t.Fatalf("settings rewritten:\n%s", raw)
	}

	emptyPath := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(emptyPath, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty, err := Open(emptyPath, "").Load()
	if err != nil {
		t.Fatal(err)
	}
	on, ok := empty.Get("modules").Get("clock").Get("enabled").Bool()
	if !ok || !on {
		t.Fatal("empty object did not gain modules.clock")
	}
}

func TestSeedMatchesExampleConfig(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "config.example.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(example) != string(seedJSON) {
		t.Fatal("seed.json and config.example.json differ")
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
