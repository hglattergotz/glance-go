package contract

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/api"
	"github.com/hglattergotz/glance-go/internal/geocode"
	"github.com/hglattergotz/glance-go/internal/recipes"
	"github.com/hglattergotz/glance-go/internal/weather"
)

// TestNodeContract replays internal/contract/testdata/node-contract.json,
// recorded from the Node server with Google and OpenAI stubbed, against the
// Go server using the same stub payloads.
func TestNodeContract(t *testing.T) {
	fixture := readJSON(t, "testdata/node-contract.json")
	var rec struct {
		Seed  json.RawMessage `json:"seed"`
		Cases []recordedCase  `json:"cases"`
	}
	if err := json.Unmarshal(fixture, &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.Cases) < 40 {
		t.Fatalf("recording has %d cases; re-record with record.mjs", len(rec.Cases))
	}
	for _, id := range []string{
		"health", "photos-refresh", "missing-route", "config", "weather",
		"geocode-forward", "geocode-reverse", "geocode-zero", "geocode-zero-reverse",
		"calendar", "calendar-events", "slideshow-upload", "slideshow-image",
		"slideshow-thumbnail", "recipe-create-text", "recipe-create-url",
		"recipe-list", "tags-create", "recipe-tags-put", "recipe-get-comma-tag",
	} {
		if !hasCase(rec.Cases, id) {
			t.Fatalf("recording is missing %s", id)
		}
	}

	up := readJSON(t, "testdata/upstream.json")
	var upstream map[string]json.RawMessage
	if err := json.Unmarshal(up, &upstream); err != nil {
		t.Fatal(err)
	}
	stub := httptest.NewServer(stubHandler(t, upstream))
	t.Cleanup(stub.Close)
	pageHTML := mustRead(t, "testdata/recipe-page.html")
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(pageHTML)
	}))
	t.Cleanup(page.Close)
	pageURL := page.URL + "/recipe"

	origWeather, origGeo, origChat := weather.BaseURL, geocode.Endpoint, recipes.ChatCompletionsURL
	t.Cleanup(func() {
		weather.BaseURL = origWeather
		geocode.Endpoint = origGeo
		recipes.ChatCompletionsURL = origChat
	})
	weather.BaseURL = stub.URL + "/v1"
	geocode.Endpoint = stub.URL + "/maps/api/geocode/json"
	recipes.ChatCompletionsURL = stub.URL + "/v1/chat/completions"

	dir := t.TempDir()
	app, err := api.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if err := os.WriteFile(filepath.Join(dir, "config.json"), rec.Seed, 0o644); err != nil {
		t.Fatal(err)
	}
	app.HTTP = &http.Client{Timeout: 30 * time.Second, Transport: loopbackOnly()}

	rules := loadDivergences(t)
	for _, c := range rec.Cases {
		t.Run(c.ID, func(t *testing.T) {
			got := replay(t, app, c, pageURL)
			rule := rules[c.ID]
			if c.ID == "health" {
				assertHealth(t, got, c)
				return
			}
			if c.ID == "calendar-events" {
				assertCalendarEvents(t, got, c)
				return
			}
			if rule.GoStatus != 0 && c.Status != rule.GoStatus {
				if got.Code != rule.GoStatus {
					t.Fatalf("status %d, want %d (%s)\n%s", got.Code, rule.GoStatus, rule.Note, got.Body.String())
				}
				if rule.GoMessage != "" && !strings.Contains(got.Body.String(), rule.GoMessage) {
					t.Fatalf("body %s, want %q (%s)", got.Body.String(), rule.GoMessage, rule.Note)
				}
				return
			}
			if got.Code != c.Status {
				t.Fatalf("status go %d node %d\n%s", got.Code, c.Status, got.Body.String())
			}
			if c.BodyKind != "" {
				assertBinary(t, c, got)
				return
			}
			assertJSON(t, c, got, rule)
		})
	}
}

type recordedCase struct {
	ID          string            `json:"id"`
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	JSON        json.RawMessage   `json:"json"`
	Raw         string            `json:"raw"`
	ContentType string            `json:"contentType"`
	Multipart   []recordedPart    `json:"multipart"`
	Status      int               `json:"status"`
	Response    json.RawMessage   `json:"response"`
	Headers     map[string]string `json:"headers"`
	BodyKind    string            `json:"bodyKind"`
	BodySHA     string            `json:"bodySha256"`
	CompareBody bool              `json:"compareBody"`
}

type recordedPart struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Type     string `json:"type"`
	Body     string `json:"body"`
}

type divergence struct {
	Note      string                     `json:"note"`
	Ignore    []string                   `json:"ignore"`
	Go        map[string]json.RawMessage `json:"go"`
	GoStatus  int                        `json:"goStatus"`
	GoMessage string                     `json:"goMessage"`
}

func loadDivergences(t *testing.T) map[string]divergence {
	t.Helper()
	var file struct {
		Cases map[string]divergence `json:"cases"`
	}
	if err := json.Unmarshal(readJSON(t, "testdata/divergences.json"), &file); err != nil {
		t.Fatal(err)
	}
	if file.Cases == nil {
		file.Cases = map[string]divergence{}
	}
	return file.Cases
}

func replay(t *testing.T, app *api.App, c recordedCase, pageURL string) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	header := make(http.Header)
	switch {
	case len(c.JSON) > 0 && string(c.JSON) != "null":
		raw := strings.ReplaceAll(string(c.JSON), "{{page}}", pageURL)
		body = strings.NewReader(raw)
		header.Set("Content-Type", "application/json")
	case c.Raw != "":
		body = strings.NewReader(c.Raw)
		header.Set("Content-Type", c.ContentType)
	case len(c.Multipart) > 0:
		buf, ct := multipartBody(t, c.Multipart)
		body = buf
		header.Set("Content-Type", ct)
	}
	req := httptest.NewRequest(c.Method, c.Path, body)
	req.Header = header
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func multipartBody(t *testing.T, parts []recordedPart) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, part := range parts {
		if part.Filename != "" {
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, part.Name, part.Filename))
			if part.Type != "" {
				h.Set("Content-Type", part.Type)
			}
			fw, err := w.CreatePart(h)
			if err != nil {
				t.Fatal(err)
			}
			data, err := base64.StdEncoding.DecodeString(part.Body)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := fw.Write(data); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := w.WriteField(part.Name, part.Body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

func assertHealth(t *testing.T, got *httptest.ResponseRecorder, c recordedCase) {
	t.Helper()
	if got.Code != c.Status {
		t.Fatalf("status go %d node %d", got.Code, c.Status)
	}
	goBody := decodeJSON(t, got.Body.Bytes())
	nodeBody := decodeJSON(t, c.Response)
	env, _ := goBody["environment"].(string)
	if env != "production" {
		t.Fatalf("environment %q", env)
	}
	if _, ok := goBody["version"].(string); !ok {
		t.Fatal("health missing version")
	}
	if _, ok := goBody["commit"].(string); !ok {
		t.Fatal("health missing commit")
	}
	delete(goBody, "environment")
	delete(goBody, "version")
	delete(goBody, "commit")
	scrub(goBody)
	scrub(nodeBody)
	if d := collectDiffs(nodeBody, goBody); len(d) > 0 {
		t.Fatalf("health\n%s", strings.Join(d, "\n"))
	}
}

func assertCalendarEvents(t *testing.T, got *httptest.ResponseRecorder, c recordedCase) {
	t.Helper()
	if got.Code != c.Status || c.Status != http.StatusOK {
		t.Fatalf("status go %d node %d", got.Code, c.Status)
	}
	node := string(c.Response)
	for _, title := range []string{"Team Meeting", "Doctor Appointment", "Project Deadline", "Lunch with Sarah"} {
		if !strings.Contains(node, title) {
			t.Fatalf("node recording lost the mock event %s", title)
		}
	}
	var body map[string]any
	if err := json.Unmarshal(got.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["configured"] != false || body["message"] != "calendar not configured" {
		t.Fatalf("go events %#v", body)
	}
	events, _ := body["events"].([]any)
	if len(events) != 0 || strings.Contains(got.Body.String(), "Team Meeting") {
		t.Fatalf("go returned mock events: %s", got.Body.String())
	}
}

func assertBinary(t *testing.T, c recordedCase, got *httptest.ResponseRecorder) {
	t.Helper()
	if media(got.Header().Get("Content-Type")) != media(c.Headers["content-type"]) {
		t.Fatalf("content-type go %q node %q", got.Header().Get("Content-Type"), c.Headers["content-type"])
	}
	if strings.TrimSpace(got.Header().Get("Cache-Control")) != strings.TrimSpace(c.Headers["cache-control"]) {
		t.Fatalf("cache-control go %q node %q", got.Header().Get("Cache-Control"), c.Headers["cache-control"])
	}
	if strings.Contains(c.Path, "/thumbnail/") {
		if !bytes.HasPrefix(got.Body.Bytes(), []byte{0xff, 0xd8, 0xff}) {
			t.Fatalf("thumbnail is not a jpeg")
		}
		return
	}
	if c.CompareBody {
		sum := sha256.Sum256(got.Body.Bytes())
		if hex.EncodeToString(sum[:]) != c.BodySHA {
			t.Fatalf("body sha go %s node %s", hex.EncodeToString(sum[:]), c.BodySHA)
		}
	}
}

func assertJSON(t *testing.T, c recordedCase, got *httptest.ResponseRecorder, rule divergence) {
	t.Helper()
	goBody := decodeJSON(t, got.Body.Bytes())
	nodeBody := decodeJSON(t, c.Response)
	for path, raw := range rule.Go {
		var want any
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		have, ok := valueAt(goBody, path)
		if !ok || !reflect.DeepEqual(have, want) {
			t.Fatalf("%s: go %#v want %#v (%s)", path, have, want, rule.Note)
		}
	}
	for _, path := range rule.Ignore {
		deleteAt(goBody, path)
		deleteAt(nodeBody, path)
	}
	scrub(goBody)
	scrub(nodeBody)
	if d := collectDiffs(nodeBody, goBody); len(d) > 0 {
		note := rule.Note
		if note != "" {
			note = " (" + note + ")"
		}
		t.Fatalf("%s%s\n%s", c.ID, note, strings.Join(d, "\n"))
	}
}

func decodeJSON(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("json: %v\n%s", err, raw)
	}
	obj, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("json object, got %T", v)
	}
	return obj
}

func scrub(v any) {
	switch t := v.(type) {
	case map[string]any:
		for _, key := range []string{"timestamp", "createdAt", "updatedAt", "lastUpdated", "fetchedAt", "currentTime", "weekStart", "weekEnd", "stack"} {
			delete(t, key)
		}
		if _, ok := t["statusCode"]; ok {
			delete(t, "url")
			if _, isBool := t["error"].(bool); isBool {
				delete(t, "error")
			}
		}
		for _, child := range t {
			scrub(child)
		}
	case []any:
		for _, child := range t {
			scrub(child)
		}
	}
}

func collectDiffs(node, goBody any) []string {
	var out []string
	walkDiff("", node, goBody, &out)
	return out
}

func walkDiff(path string, node, goBody any, out *[]string) {
	if len(*out) >= 24 {
		return
	}
	nm, nok := node.(map[string]any)
	gm, gok := goBody.(map[string]any)
	if nok || gok {
		if !nok || !gok {
			*out = append(*out, fmt.Sprintf("%s: node %T go %T", pathLabel(path), node, goBody))
			return
		}
		keys := map[string]bool{}
		for k := range nm {
			keys[k] = true
		}
		for k := range gm {
			keys[k] = true
		}
		names := make([]string, 0, len(keys))
		for k := range keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			_, inN := nm[k]
			_, inG := gm[k]
			next := k
			if path != "" {
				next = path + "." + k
			}
			if inN != inG {
				*out = append(*out, fmt.Sprintf("%s: present node %v go %v", next, inN, inG))
				continue
			}
			walkDiff(next, nm[k], gm[k], out)
		}
		return
	}
	na, nok := node.([]any)
	ga, gok := goBody.([]any)
	if nok || gok {
		if !nok || !gok || len(na) != len(ga) {
			*out = append(*out, fmt.Sprintf("%s: node %#v go %#v", pathLabel(path), node, goBody))
			return
		}
		for i := range na {
			walkDiff(fmt.Sprintf("%s[%d]", path, i), na[i], ga[i], out)
		}
		return
	}
	if !reflect.DeepEqual(node, goBody) {
		*out = append(*out, fmt.Sprintf("%s: node %#v go %#v", pathLabel(path), node, goBody))
	}
}

func pathLabel(path string) string {
	if path == "" {
		return "$"
	}
	return path
}

func valueAt(v any, path string) (any, bool) {
	cur := v
	ok := true
	for _, seg := range splitPath(path) {
		if !ok || seg.star {
			return nil, false
		}
		if seg.index >= 0 {
			arr, isArr := cur.([]any)
			if !isArr || seg.index >= len(arr) {
				return nil, false
			}
			cur = arr[seg.index]
			continue
		}
		obj, isObj := cur.(map[string]any)
		if !isObj {
			return nil, false
		}
		cur, ok = obj[seg.name]
	}
	return cur, ok
}

func deleteAt(v any, path string) {
	drop(v, splitPath(path))
}

func drop(v any, segs []pathSeg) {
	if len(segs) == 0 {
		return
	}
	seg := segs[0]
	rest := segs[1:]
	if seg.star {
		arr, ok := v.([]any)
		if !ok {
			return
		}
		for _, item := range arr {
			drop(item, rest)
		}
		return
	}
	if seg.index >= 0 {
		arr, ok := v.([]any)
		if !ok || seg.index >= len(arr) {
			return
		}
		drop(arr[seg.index], rest)
		return
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return
	}
	if len(rest) == 0 {
		delete(obj, seg.name)
		return
	}
	drop(obj[seg.name], rest)
}

type pathSeg struct {
	name  string
	index int
	star  bool
}

func splitPath(path string) []pathSeg {
	var out []pathSeg
	for _, part := range strings.Split(path, ".") {
		if part == "" {
			continue
		}
		name := part
		if i := strings.IndexByte(part, '['); i >= 0 {
			name = part[:i]
			rest := part[i:]
			if name != "" {
				out = append(out, pathSeg{name: name, index: -1})
			}
			for len(rest) > 0 && rest[0] == '[' {
				end := strings.IndexByte(rest, ']')
				if end < 0 {
					break
				}
				token := rest[1:end]
				rest = rest[end+1:]
				if token == "*" {
					out = append(out, pathSeg{index: -1, star: true})
				} else {
					n := 0
					fmt.Sscanf(token, "%d", &n)
					out = append(out, pathSeg{index: n})
				}
			}
			continue
		}
		out = append(out, pathSeg{name: name, index: -1})
	}
	return out
}

func stubHandler(t *testing.T, upstream map[string]json.RawMessage) http.Handler {
	t.Helper()
	write := func(w http.ResponseWriter, raw json.RawMessage) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.Contains(path, "forecast/hours"):
			write(w, upstream["hourly"])
		case strings.Contains(path, "forecast/days"):
			write(w, upstream["daily"])
		case strings.Contains(path, "currentConditions"):
			write(w, upstream["current"])
		case strings.Contains(path, "geocode"):
			address := strings.ToLower(r.URL.Query().Get("address"))
			latlng := r.URL.Query().Get("latlng")
			if strings.Contains(address, "nowhere") || strings.HasPrefix(latlng, "0,0") || strings.HasPrefix(latlng, "0.0,0") {
				write(w, upstream["geocodeZero"])
				return
			}
			write(w, upstream["geocodeOK"])
		case strings.Contains(path, "chat/completions"):
			raw, _ := io.ReadAll(r.Body)
			content := upstream["recipe"]
			text := string(raw)
			if strings.Contains(text, "OCR assistant") {
				content = upstream["ocr"]
			} else if strings.Contains(text, "recipe detection assistant") {
				content = upstream["detection"]
			}
			var message string
			if err := json.Unmarshal(content, &message); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "chatcmpl-stub", "object": "chat.completion", "created": 1, "model": "gpt-test",
				"choices": []any{map[string]any{
					"index":         0,
					"message":       map[string]any{"role": "assistant", "content": message},
					"finish_reason": "stop",
				}},
			})
		default:
			http.NotFound(w, r)
		}
	})
}

func loopbackOnly() *http.Transport {
	dialer := &net.Dialer{}
	return &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if host != "127.0.0.1" && host != "::1" {
				return nil, fmt.Errorf("refusing non-local host %s", host)
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
}

func hasCase(cases []recordedCase, id string) bool {
	for _, c := range cases {
		if c.ID == id {
			return true
		}
	}
	return false
}

func media(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if i := strings.IndexByte(v, ';'); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v
}

func readJSON(t *testing.T, name string) []byte {
	t.Helper()
	b := mustRead(t, name)
	if len(bytes.TrimSpace(b)) == 0 {
		t.Fatalf("%s is empty; record the Node contract with internal/contract/record.mjs", name)
	}
	return b
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return b
}
