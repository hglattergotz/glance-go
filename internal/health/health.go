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
)

// DatabaseCheck is the checks.database value until the SQLite open lands.
// The process is up, and the body still carries status ok, which is what
// `glance healthcheck` and the image HEALTHCHECK require.
const DatabaseCheck = "not_implemented"

// ServeHTTP answers GET /api/health.
func ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := json.Marshal(map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks": map[string]string{
			"database": DatabaseCheck,
		},
	})
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(body, '\n'))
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
