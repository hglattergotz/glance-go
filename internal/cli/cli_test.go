package cli

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/health"
	"github.com/hglattergotz/glance-go/internal/lockfile"
	"github.com/hglattergotz/glance-go/internal/version"
)

func env(kv ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return func(k string) string { return m[k] }
}

func runCLI(args []string, getenv func(string) string) (int, string, string) {
	return runCLIIn(args, nil, getenv)
}

func runCLIIn(args []string, stdin io.Reader, getenv func(string) string) (int, string, string) {
	if getenv == nil {
		getenv = env()
	}
	var stdout, stderr bytes.Buffer
	code := mainEnv(args, stdin, &stdout, &stderr, getenv)
	return code, stdout.String(), stderr.String()
}

func TestRootHelpListsEveryCommand(t *testing.T) {
	code, stdout, stderr := runCLI([]string{"--help"}, nil)
	if code != 0 {
		t.Fatalf("exit %d stderr %s", code, stderr)
	}
	for _, c := range commands {
		if !strings.Contains(stdout, c.name) {
			t.Errorf("help missing %q\n%s", c.name, stdout)
		}
	}
	code, stdout, stderr = runCLI([]string{"-h"}, nil)
	if code != 0 || !strings.Contains(stdout, "serve") {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	code, _, stderr = runCLI([]string{"help"}, nil)
	if code != 0 {
		t.Fatalf("help command exit %d %s", code, stderr)
	}
}

func TestNoCommandIsUsage(t *testing.T) {
	code, stdout, stderr := runCLI(nil, nil)
	if code != 2 {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "command is required") {
		t.Fatalf("stderr %s", stderr)
	}
}

func TestCommandHelp(t *testing.T) {
	cases := []struct {
		args []string
		want []string
		ban  string
	}{
		{[]string{"serve", "--help"}, []string{"--addr", "--data-dir", "/manage", "/api/health"}, "Not implemented yet."},
		{[]string{"healthcheck", "-h"}, []string{"--url", "--timeout", `"ok"`}, "Not implemented yet."},
		{[]string{"version", "--help"}, []string{"glance version", "--data-dir"}, "Not implemented yet."},
		{[]string{"backup", "--help"}, []string{"--data-dir", "manual-"}, "Not implemented yet."},
		{[]string{"restore", "--help"}, []string{"--from", "--data-dir", "glance.lock"}, "Not implemented yet."},
		{[]string{"db", "check", "--help"}, []string{"glance.db", "--data-dir", "integrity_check"}, "Not implemented yet."},
		{[]string{"geocode", "retry", "--help"}, []string{"--limit", "--data-dir", "pending"}, "Not implemented yet."},
		{[]string{"thumbnails", "rebuild", "--help"}, []string{"--data-dir", ".thumbnails", "left in place"}, "Not implemented yet."},
		{[]string{"config", "validate", "--help"}, []string{"config.json", "--data-dir"}, "Not implemented yet."},
		{[]string{"recipe", "--help"}, []string{"glance recipe prompt", "Pancakes", "tagIds", "one transaction"}, "Not implemented yet."},
		{[]string{"recipe", "create", "--help"}, []string{"glance recipe prompt", "Pancakes", "does not call OpenAI"}, "Not implemented yet."},
		{[]string{"recipe", "search", "--help"}, []string{`"id"`, "title", "tags"}, ""},
		{[]string{"recipe", "prompt", "--help"}, []string{"ingestion prompt"}, ""},
		{[]string{"db", "--help"}, []string{"check"}, "Not implemented yet."},
		{[]string{"geocode", "--help"}, []string{"retry"}, ""},
		{[]string{"thumbnails", "--help"}, []string{"rebuild"}, ""},
		{[]string{"config", "--help"}, []string{"validate"}, ""},
		{[]string{"help", "serve"}, []string{"--addr"}, ""},
		{[]string{"help", "db", "check"}, []string{"glance.db"}, ""},
		{[]string{"--help", "backup"}, []string{"manual-"}, "Not implemented yet."},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			code, stdout, stderr := runCLI(tc.args, nil)
			if code != 0 {
				t.Fatalf("exit %d stderr %s\nstdout %s", code, stderr, stdout)
			}
			for _, want := range tc.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("missing %q\n%s", want, stdout)
				}
			}
			if tc.ban != "" && strings.Contains(stdout, tc.ban) {
				t.Errorf("help should not contain %q\n%s", tc.ban, stdout)
			}
		})
	}
}

func TestDataDirPrecedence(t *testing.T) {
	inv, err := parse([]string{"serve"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.dataDir != "data" || inv.addr != "127.0.0.1:3012" {
		t.Fatalf("defaults %+v", inv)
	}

	inv, err = parse([]string{"serve"}, env("GLANCE_DATA_DIR", "/from/env"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.dataDir != "/from/env" {
		t.Fatalf("env data dir %q", inv.dataDir)
	}

	inv, err = parse([]string{"--data-dir", "/flag", "serve"}, env("GLANCE_DATA_DIR", "/from/env"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.dataDir != "/flag" {
		t.Fatalf("flag should beat env, got %q", inv.dataDir)
	}

	inv, err = parse([]string{"--data-dir", "/global", "serve", "--data-dir", "/command"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.dataDir != "/command" {
		t.Fatalf("command flag should beat global, got %q", inv.dataDir)
	}

	inv, err = parse([]string{"serve", "--data-dir=/eq"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.dataDir != "/eq" {
		t.Fatalf("equals form %q", inv.dataDir)
	}
}

func TestAddrAndHealthDefaults(t *testing.T) {
	inv, err := parse([]string{"serve"}, env("HOST", "0.0.0.0", "PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.addr != "0.0.0.0:3000" {
		t.Fatalf("addr %q", inv.addr)
	}

	inv, err = parse([]string{"serve"}, env("PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.addr != "127.0.0.1:3000" {
		t.Fatalf("addr %q", inv.addr)
	}

	inv, err = parse([]string{"serve"}, env("HOST", "::", "PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.addr != "[::]:3000" {
		t.Fatalf("addr %q", inv.addr)
	}

	inv, err = parse([]string{"serve"}, env("GLANCE_ADDR", "10.0.0.1:9", "PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.addr != "10.0.0.1:9" {
		t.Fatalf("GLANCE_ADDR %q", inv.addr)
	}

	inv, err = parse([]string{"serve", "--addr", ":9"}, env("GLANCE_ADDR", "10.0.0.1:1", "PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.addr != ":9" {
		t.Fatalf("--addr %q", inv.addr)
	}

	inv, err = parse([]string{"healthcheck"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.url != "http://127.0.0.1:3012/api/health" || inv.timeout != 5*time.Second {
		t.Fatalf("health defaults %+v", inv)
	}

	inv, err = parse([]string{"healthcheck"}, env("PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.url != "http://127.0.0.1:3000/api/health" {
		t.Fatalf("health url %q", inv.url)
	}

	inv, err = parse([]string{"healthcheck", "--url", "http://example/api/health", "--timeout", "1500ms"}, env("PORT", "3000"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.url != "http://example/api/health" || inv.timeout != 1500*time.Millisecond {
		t.Fatalf("health flags %+v", inv)
	}
}

func TestParseSubcommands(t *testing.T) {
	inv, err := parse([]string{"geocode", "retry", "--limit", "10", "--data-dir", "/d"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.name != "geocode retry" || inv.limit != 10 || inv.dataDir != "/d" {
		t.Fatalf("%+v", inv)
	}

	inv, err = parse([]string{"restore", "--from", "manual.db"}, env())
	if err != nil {
		t.Fatal(err)
	}
	if inv.name != "restore" || inv.from != "manual.db" {
		t.Fatalf("%+v", inv)
	}

	_, err = parse([]string{"restore"}, env())
	if err == nil || !strings.Contains(err.Error(), "--from") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"geocode", "retry", "--limit", "0"}, env())
	if err == nil || !strings.Contains(err.Error(), "--limit") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"db"}, env())
	if err == nil || !strings.Contains(err.Error(), "check") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"db", "nope"}, env())
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"nope"}, env())
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"version", "extra"}, env())
	if err == nil || !strings.Contains(err.Error(), "unexpected argument") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"--data-dir"}, env())
	if err == nil || !strings.Contains(err.Error(), "--data-dir") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"--bogus", "serve"}, env())
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"serve", "--bogus"}, env())
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Fatalf("err %v", err)
	}

	_, err = parse([]string{"healthcheck", "--timeout", "0s"}, env())
	if err == nil || !strings.Contains(err.Error(), "--timeout") {
		t.Fatalf("err %v", err)
	}
}

func TestUsageExitCode(t *testing.T) {
	code, _, stderr := runCLI([]string{"restore"}, nil)
	if code != 2 || !strings.Contains(stderr, "--from") {
		t.Fatalf("exit %d stderr %s", code, stderr)
	}
	code, _, stderr = runCLI([]string{"nope"}, nil)
	if code != 2 || !strings.Contains(stderr, "glance:") {
		t.Fatalf("exit %d stderr %s", code, stderr)
	}
	code, stdout, stderr := runCLI([]string{"serve", "--bogus"}, nil)
	if code != 2 || stdout != "" || !strings.Contains(stderr, "bogus") {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
}

func TestThumbnailsRebuild(t *testing.T) {
	dir := t.TempDir()
	slide := filepath.Join(dir, "slideshow")
	if err := os.MkdirAll(filepath.Join(slide, ".thumbnails"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(slide, "old_images"), 0o755); err != nil {
		t.Fatal(err)
	}
	png := tinyPNG(t)
	if err := os.WriteFile(filepath.Join(slide, "a.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, ".thumbnails", "a.png"), []byte("KEEP"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "b.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "old_images", "c.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, ".hidden.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCLI([]string{"--data-dir", dir, "thumbnails", "rebuild"}, nil)
	if code != 0 || stderr != "" || stdout != "created 1 skipped 1\n" {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	kept, err := os.ReadFile(filepath.Join(slide, ".thumbnails", "a.png"))
	if err != nil || string(kept) != "KEEP" {
		t.Fatalf("kept %q %v", kept, err)
	}
	made, err := os.ReadFile(filepath.Join(slide, ".thumbnails", "b.png"))
	if err != nil || len(made) < 2 || made[0] != 0xFF || made[1] != 0xD8 {
		t.Fatalf("thumb %v %v", made, err)
	}
	if _, err := os.Stat(filepath.Join(slide, ".thumbnails", "c.png")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(slide, ".thumbnails", ".hidden.png")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestThumbnailsRebuildEmpty(t *testing.T) {
	dir := t.TempDir()
	code, stdout, stderr := runCLI([]string{"--data-dir", dir, "thumbnails", "rebuild"}, nil)
	if code != 0 || stderr != "" || stdout != "created 0 skipped 0\n" {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 4))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestVersion(t *testing.T) {
	origV, origC := version.Version, version.Commit
	t.Cleanup(func() {
		version.Version = origV
		version.Commit = origC
	})
	version.Version = "0.0.0-test"
	version.Commit = ""
	code, stdout, stderr := runCLI([]string{"version"}, nil)
	if code != 0 || stdout != "glance 0.0.0-test\n" {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	version.Commit = "abc123"
	code, stdout, stderr = runCLI([]string{"version", "--data-dir", "somewhere"}, nil)
	if code != 0 || stdout != "glance 0.0.0-test (abc123)\n" {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
}

func TestHealthcheckCommand(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(health.ServeHTTP))
	t.Cleanup(srv.Close)

	code, stdout, stderr := runCLI([]string{"healthcheck", "--url", srv.URL}, nil)
	if code != 0 || stdout != "ok\n" {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"degraded"}`))
	}))
	t.Cleanup(bad.Close)
	code, stdout, stderr = runCLI([]string{"healthcheck", "--url", bad.URL, "--timeout", "1s"}, nil)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "degraded") {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}

	code, _, stderr = runCLI([]string{"healthcheck", "--url", "http://127.0.0.1:1/api/health", "--timeout", "250ms"}, nil)
	if code != 1 || !strings.Contains(stderr, "healthcheck:") {
		t.Fatalf("exit %d stderr %s", code, stderr)
	}
}

func TestDataCommands(t *testing.T) {
	dir := t.TempDir()
	code, stdout, stderr := runCLI([]string{"--data-dir", dir, "backup"}, nil)
	if code != 0 || !strings.Contains(stdout, "manual-") {
		t.Fatalf("backup exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "db", "check"}, nil)
	if code != 0 || stdout != "ok\n" {
		t.Fatalf("db check exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	code, _, stderr = runCLI([]string{"--data-dir", dir, "config", "validate"}, nil)
	if code != 1 || !strings.Contains(stderr, "config validate") {
		t.Fatalf("missing config exit %d stderr %s", code, stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{\n  \"google\": {\"apiKey\": \"\"}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "config", "validate"}, nil)
	if code != 0 || stdout != "ok\n" {
		t.Fatalf("validate exit %d stdout %q stderr %s", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "geocode", "retry", "--limit", "1"}, nil)
	if code != 0 || stdout != "skipped\n" {
		t.Fatalf("geocode exit %d stdout %q stderr %s", code, stdout, stderr)
	}

	lock, err := lockfile.Acquire(filepath.Join(dir, "glance.lock"))
	if err != nil {
		t.Fatal(err)
	}
	from := filepath.Join(dir, "backups")
	matches, _ := filepath.Glob(filepath.Join(from, "manual-*.db"))
	if len(matches) == 0 {
		t.Fatal("no manual backup")
	}
	code, _, stderr = runCLI([]string{"--data-dir", dir, "restore", "--from", matches[0]}, nil)
	if code != 1 || !strings.Contains(stderr, "server is running") {
		t.Fatalf("restore exit %d stderr %s", code, stderr)
	}
	_ = lock.Close()
}

func TestHealthcheckOpensDatabaseWhenPresent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(health.ServeHTTP))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "glance.db"), []byte("not a database"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCLI([]string{"--data-dir", dir, "healthcheck", "--url", srv.URL}, nil)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "database") {
		t.Fatalf("exit %d stdout %q stderr %s", code, stdout, stderr)
	}
}

func TestMainHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Main([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "config validate") {
		t.Fatalf("stdout %s", stdout.String())
	}
}
