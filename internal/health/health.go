// Package health is the /api/health response and the client that checks it.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hglattergotz/glance-go/internal/version"
)

// Write answers GET /api/health.
// databaseOK false is HTTP 503 with status degraded. The body always has
// checks.database, version, and commit. version and commit are the build
// identity from internal/version (ldflags -X). commit is empty on a local build.
func Write(w http.ResponseWriter, r *http.Request, databaseOK bool, environment string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status := "ok"
	code := http.StatusOK
	check := "ok"
	if !databaseOK {
		status = "degraded"
		code = http.StatusServiceUnavailable
		check = "error"
	}
	body := map[string]any{
		"status":    status,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks": map[string]string{
			"database": check,
		},
		"version": version.Version,
		"commit":  version.Commit,
	}
	if environment != "" {
		body["environment"] = environment
	}
	payload, err := json.Marshal(body)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(append(payload, '\n'))
}

// ServeHTTP reports a healthy database. Callers that have a database use Write.
func ServeHTTP(w http.ResponseWriter, r *http.Request) {
	Write(w, r, true, "")
}

// Probe GETs rawURL and returns nil only when the response is HTTP 200 and
// the JSON status is "ok".
func Probe(ctx context.Context, rawURL string) error {
	if rawURL == "" {
		return errors.New("healthcheck: url is required")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck: GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("healthcheck: GET %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: GET %s: HTTP %d", rawURL, resp.StatusCode)
	}
	var parsed struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return fmt.Errorf("healthcheck: GET %s: %w", rawURL, err)
	}
	if parsed.Status != "ok" {
		return fmt.Errorf("healthcheck: GET %s: status %q", rawURL, parsed.Status)
	}
	return nil
}
