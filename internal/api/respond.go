package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/hglattergotz/glance-go/internal/jsonx"
)

func writeJSON(w http.ResponseWriter, code int, body any) {
	payload, err := json.Marshal(body)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(append(payload, '\n'))
}

func writeNode(w http.ResponseWriter, code int, n *jsonx.Node) {
	if n == nil {
		n = jsonx.Object()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(append(n.Marshal(), '\n'))
}

func writeError(w http.ResponseWriter, code int, statusMessage, message string) {
	if statusMessage == "" {
		statusMessage = message
	}
	if message == "" {
		message = statusMessage
	}
	writeJSON(w, code, map[string]any{
		"statusCode":    code,
		"statusMessage": statusMessage,
		"message":       message,
	})
}

// writeH3Error matches createError when the handler sets message and leaves
// statusMessage unset. Nitro then reports statusMessage as Server Error.
func writeH3Error(w http.ResponseWriter, code int, message string) {
	writeError(w, code, "Server Error", message)
}

func readNode(r *http.Request) (*jsonx.Node, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return jsonx.Parse(body)
}

func readValue(r *http.Request) (any, error) {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func asMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func textOf(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func numberOf(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	default:
		return 0, false
	}
}
