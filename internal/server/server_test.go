package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/api"
)

func TestPagesAndHealth(t *testing.T) {
	app := openTestApp(t)
	h := NewHandler(app)
	cases := []struct {
		path string
		code int
		body string
	}{
		{path: "/", code: http.StatusOK, body: "<title>Glance</title>"},
		{path: "/index.html", code: http.StatusOK, body: "<title>Glance</title>"},
		{path: "/manage", code: http.StatusOK, body: "<title>Glance Management</title>"},
		{path: "/manage/", code: http.StatusOK, body: "<title>Glance Management</title>"},
		{path: "/manage/clock", code: http.StatusOK, body: "<title>Glance Management</title>"},
		{path: "/missing", code: http.StatusNotFound},
		{path: "/api/nope", code: http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.code {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
			}
			if tc.body != "" && !strings.Contains(rec.Body.String(), tc.body) {
				t.Fatalf("body %s", rec.Body.String())
			}
		})
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) || !strings.Contains(rec.Body.String(), `"database":"ok"`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Glance-Environment") == "" {
		t.Fatal("missing environment header")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / status %d", rec.Code)
	}
}

func TestLLMsTxt(t *testing.T) {
	app := openTestApp(t)
	h := NewHandler(app)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatalf("content type %q", rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	for _, want := range []string{
		"glance recipe search",
		"POST /api/recipe/json",
		"does not call OpenAI",
		"tagIds",
		"one transaction",
		"JOY OF COOKING STYLE",
		recipesPromptMarker(),
	} {
		if !strings.Contains(body, want) {
			t.Errorf("llms.txt missing %q", want)
		}
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/llms.txt", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /llms.txt %d", rec.Code)
	}
}

func recipesPromptMarker() string {
	return "IMPORTANT: Return ONLY the JSON object"
}

func TestServeAndStop(t *testing.T) {
	app := openTestApp(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, app) }()

	base := "http://" + ln.Addr().String()
	var body []byte
	var resp *http.Response
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err = http.Get(base + "/")
		if err == nil {
			body, err = io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "<title>Glance</title>") || strings.Contains(string(body), "placeholder") {
		t.Fatalf("display %d %s", resp.StatusCode, body)
	}

	resp, err = http.Get(base + "/manage")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "<title>Glance Management</title>") || strings.Contains(string(body), "placeholder") {
		t.Fatalf("manage %d %s", resp.StatusCode, body)
	}

	resp, err = http.Get(base + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"status":"ok"`) || !strings.Contains(string(body), `"database":"ok"`) {
		t.Fatalf("health %d %s", resp.StatusCode, body)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
}

func openTestApp(t *testing.T) *api.App {
	t.Helper()
	app, err := api.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	return app
}

func TestRunRejectsEmptyDataDir(t *testing.T) {
	err := Run(context.Background(), "127.0.0.1:0", "  ")
	if err == nil {
		t.Fatal("expected error")
	}
}
