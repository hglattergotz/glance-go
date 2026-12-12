package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigKeepsSecrets(t *testing.T) {
	app := openApp(t)
	writeConfig(t, app, `{
  "google": {"apiKey": "g-secret"},
  "openai": {"apiKey": "sk-test"},
  "modules": {"calendar": {"serviceAccount": {"private_key": "line\\na&b"}}}
}`)
	rec := call(app, http.MethodGet, "/api/config", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "g-secret") || !strings.Contains(body, "sk-test") || !strings.Contains(body, "a&b") {
		t.Fatalf("secrets missing: %s", body)
	}
	rec = call(app, http.MethodPost, "/api/config", `{"display":{"debugMode":true}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/config", "")
	body = rec.Body.String()
	if !strings.Contains(body, "g-secret") || !strings.Contains(body, "debugMode") {
		t.Fatalf("merge dropped a key: %s", body)
	}
	rec = call(app, http.MethodPost, "/api/config/extra", `{"enabled":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("module %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/config/extra", "")
	if !strings.Contains(rec.Body.String(), `"enabled":true`) && !strings.Contains(rec.Body.String(), `"enabled": true`) {
		t.Fatalf("module get %s", rec.Body.String())
	}
}

func TestHealthDegradedWhenDatabaseClosed(t *testing.T) {
	app := openApp(t)
	if err := app.DB.Close(); err != nil {
		t.Fatal(err)
	}
	rec := call(app, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"degraded"`) || !strings.Contains(rec.Body.String(), `"database":"error"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHealthOK(t *testing.T) {
	app := openApp(t)
	rec := call(app, http.MethodGet, "/api/health", "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"database":"ok"`) || !strings.Contains(body, `"environment":"production"`) || !strings.Contains(body, `"version":`) || !strings.Contains(body, `"commit":`) {
		t.Fatalf("%d %s", rec.Code, body)
	}
}

func TestCalendarWithoutKeyIsNotMockData(t *testing.T) {
	app := openApp(t)
	writeConfig(t, app, `{"modules":{"calendar":{"weekStartDay":"monday","showAllDayEvents":false}}}`)
	rec := call(app, http.MethodGet, "/api/calendar/events", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "Team Meeting") || strings.Contains(body, "mock-1") {
		t.Fatalf("mock events returned: %s", body)
	}
	if !strings.Contains(body, `"configured":false`) || !strings.Contains(body, `"events":[]`) {
		t.Fatalf("body %s", body)
	}
	rec = call(app, http.MethodGet, "/api/calendar", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("list %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/no-such", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "API endpoint not found") {
		t.Fatalf("missing %d %s", rec.Code, rec.Body.String())
	}
}

func TestRecipeTagWithCommaAndNotImplementedCreate(t *testing.T) {
	app := openApp(t)
	rec := call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":"salt, pepper"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"created":true`) || !strings.Contains(rec.Body.String(), `"recipeCount":0`) {
		t.Fatalf("create %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe/tags", "")
	if !strings.Contains(rec.Body.String(), "salt, pepper") || !strings.Contains(rec.Body.String(), `"recipeCount":0`) {
		t.Fatalf("tags %s", rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":"x"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"Tag name must be at least 2 characters"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("short %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPut, "/api/recipe/tags/1", `{"name":"salt and pepper"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"recipeCount":0`) || !strings.Contains(rec.Body.String(), "salt and pepper") {
		t.Fatalf("rename %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/create", `{"title":"Soup"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"No file provided"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("create recipe %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/slideshow/upload", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"No files provided"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("upload %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/photos/refresh-stream", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Photos module not implemented") {
		t.Fatalf("photos %d %s", rec.Code, rec.Body.String())
	}
}

func TestSlideshowDeleteRemovesMissingFileRow(t *testing.T) {
	app := openApp(t)
	if _, err := app.DB.Exec(`INSERT INTO photos (filename, orientation, width, height) VALUES ('gone.jpg', 'landscape', 10, 8)`); err != nil {
		t.Fatal(err)
	}
	rec := call(app, http.MethodPost, "/api/slideshow/delete", `{"filenames":["gone.jpg","../x"," .hidden"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, `"deleted":["gone.jpg"]`) || !strings.Contains(body, "database record removed") {
		t.Fatalf("missing file counted as deleted: %s", body)
	}
	var n int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM photos`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("row remains %d body %s", n, body)
	}
}

func TestWeatherRequiresKeyAndLocation(t *testing.T) {
	app := openApp(t)
	writeConfig(t, app, `{}`)
	rec := call(app, http.MethodGet, "/api/weather", "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Google API key not configured") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	writeConfig(t, app, `{"google":{"apiKey":"k"},"modules":{"weather":{"enabled":true}}}`)
	rec = call(app, http.MethodGet, "/api/weather", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Weather location not configured") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestPutRecipeCoercesZeroTime(t *testing.T) {
	app := openApp(t)
	res, err := app.DB.Exec(`INSERT INTO recipes (title, ingredients, instructions, source_type) VALUES ('Soup', '[]', '[]', 'text')`)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	rec := call(app, http.MethodPut, "/api/recipe/"+itoa(id), `{"prepTimeMinutes":0,"cookTimeMinutes":"45 min","equipment":"nope"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var prep, cook any
	var source, equipment string
	if err := app.DB.QueryRow(`SELECT prep_time_minutes, cook_time_minutes, timing_source, equipment FROM recipes WHERE id = ?`, id).Scan(&prep, &cook, &source, &equipment); err != nil {
		t.Fatal(err)
	}
	if prep != nil {
		t.Fatalf("prep %v", prep)
	}
	if cook != int64(45) && cook != 45 {
		t.Fatalf("cook %v (%T)", cook, cook)
	}
	if source != "manual" || equipment != "[]" {
		t.Fatalf("source %s equipment %s", source, equipment)
	}
}

func openApp(t *testing.T) *App {
	t.Helper()
	app, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	return app
}

func writeConfig(t *testing.T, app *App, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(app.DataDir, "config.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func call(app *App, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func itoa(id int64) string {
	if id == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	n := id
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
