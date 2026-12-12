package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/lockfile"
	"github.com/hglattergotz/glance-go/internal/version"
)

func TestRunServesHealthAndReleasesTheLock(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- Run(ctx, addr, dir) }()

	var body string
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/api/health")
		if err == nil {
			raw, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			body = string(raw)
			if resp.StatusCode == http.StatusOK &&
				strings.Contains(body, `"status":"ok"`) &&
				strings.Contains(body, `"database":"ok"`) &&
				strings.Contains(body, `"version":"`+version.Version+`"`) &&
				strings.Contains(body, `"commit":"`+version.Commit+`"`) {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("health %v %s", err, body)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "glance.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := lockfile.Acquire(filepath.Join(dir, "glance.lock")); err == nil || !strings.Contains(err.Error(), "server is running") {
		t.Fatalf("lock while serving: %v", err)
	}

	other := freeAddr(t)
	second := make(chan error, 1)
	go func() { second <- Run(context.Background(), other, dir) }()
	select {
	case err := <-second:
		if err == nil || !strings.Contains(err.Error(), "server is running") {
			t.Fatalf("second server %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second server did not stop")
	}

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
	held, err := lockfile.Acquire(filepath.Join(dir, "glance.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunRejectsEmptyAddr(t *testing.T) {
	err := Run(context.Background(), "  ", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "addr is required") {
		t.Fatalf("err %v", err)
	}
}

func TestHandlerWithoutApp(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "not ready") {
		t.Fatalf("api %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD / %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/llms.txt", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD llms %d %d", rec.Code, rec.Body.Len())
	}
	if rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatalf("content type %q", rec.Header().Get("Content-Type"))
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}
