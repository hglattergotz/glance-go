package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/version"
)

func TestServeHTTPOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type %q", got)
	}
	var body struct {
		Status    string            `json:"status"`
		Timestamp string            `json:"timestamp"`
		Checks    map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" {
		t.Fatalf("status field %q", body.Status)
	}
	if body.Checks["database"] != "ok" {
		t.Fatalf("checks %+v", body.Checks)
	}
	if _, err := time.Parse(time.RFC3339, body.Timestamp); err != nil {
		t.Fatalf("timestamp %q: %v", body.Timestamp, err)
	}
}

func TestWriteReportsBuildIdentity(t *testing.T) {
	origV, origC := version.Version, version.Commit
	t.Cleanup(func() {
		version.Version = origV
		version.Commit = origC
	})

	version.Version = "1.2.3-test"
	version.Commit = ""
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	Write(rec, req, true, "production")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"version":"1.2.3-test"`) || !strings.Contains(rec.Body.String(), `"commit":""`) {
		t.Fatalf("empty commit %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) || !strings.Contains(rec.Body.String(), `"database":"ok"`) || !strings.Contains(rec.Body.String(), `"environment":"production"`) {
		t.Fatalf("existing fields dropped %s", rec.Body.String())
	}

	version.Commit = "0123456789abcdef0123456789abcdef01234567"
	rec = httptest.NewRecorder()
	Write(rec, req, false, "production")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Status      string            `json:"status"`
		Version     string            `json:"version"`
		Commit      string            `json:"commit"`
		Environment string            `json:"environment"`
		Checks      map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "degraded" || body.Checks["database"] != "error" || body.Environment != "production" {
		t.Fatalf("degraded body %+v", body)
	}
	if body.Version != "1.2.3-test" || body.Commit != "0123456789abcdef0123456789abcdef01234567" {
		t.Fatalf("identity %+v", body)
	}
}

func TestServeHTTPMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/health", nil)
	rec := httptest.NewRecorder()
	ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestProbeOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(ServeHTTP))
	t.Cleanup(srv.Close)
	if err := Probe(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
}

func TestProbeRejectsNonOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"degraded","checks":{"database":"failed"}}`))
	}))
	t.Cleanup(srv.Close)
	err := Probe(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), `"degraded"`) {
		t.Fatalf("err %v", err)
	}
}

func TestProbeRejectsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	err := Probe(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("err %v", err)
	}
}

func TestProbeRejectsBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	if err := Probe(context.Background(), srv.URL); err == nil {
		t.Fatal("expected error")
	}
}

func TestProbeUnreachable(t *testing.T) {
	err := Probe(context.Background(), "http://127.0.0.1:1/api/health")
	if err == nil || !strings.Contains(err.Error(), "healthcheck:") {
		t.Fatalf("err %v", err)
	}
}

func TestProbeRequiresURL(t *testing.T) {
	if err := Probe(context.Background(), ""); err == nil || !strings.Contains(err.Error(), "url is required") {
		t.Fatalf("err %v", err)
	}
	if err := Probe(context.Background(), "://bad"); err == nil {
		t.Fatal("invalid url was accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	srv := httptest.NewServer(http.HandlerFunc(ServeHTTP))
	t.Cleanup(srv.Close)
	if err := Probe(ctx, srv.URL); err == nil {
		t.Fatal("canceled probe succeeded")
	}
}
