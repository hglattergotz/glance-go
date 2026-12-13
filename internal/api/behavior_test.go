package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/photos"
	"github.com/hglattergotz/glance-go/internal/version"
	"github.com/hglattergotz/glance-go/internal/weather"
)

func TestHealthEchoesBuildIdentity(t *testing.T) {
	app := openApp(t)
	rec := call(app, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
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
	if body.Status != "ok" || body.Checks["database"] != "ok" || body.Environment != "production" {
		t.Fatalf("%+v", body)
	}
	if body.Version != version.Version || body.Commit != version.Commit {
		t.Fatalf("identity got %q %q want %q %q", body.Version, body.Commit, version.Version, version.Commit)
	}
	if !strings.Contains(rec.Body.String(), `"version":`) || !strings.Contains(rec.Body.String(), `"commit":`) {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestNilAppAndClosedDatabase(t *testing.T) {
	var app *App
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "not ready") {
		t.Fatalf("nil %d %s", rec.Code, rec.Body.String())
	}

	live := openApp(t)
	live.DB = nil
	live.DBErr = errors.New("closed")
	rec = call(live, http.MethodGet, "/api/recipe", "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "database is not open") {
		t.Fatalf("db %d %s", rec.Code, rec.Body.String())
	}
	rec = call(live, http.MethodPatch, "/api/recipe", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("patch %d %s", rec.Code, rec.Body.String())
	}
}

func TestRecipeListGetDeleteAndTags(t *testing.T) {
	app := openApp(t)
	body := `{
		"title":"Pancakes",
		"ingredients":[{"item":"flour","amount":"1","unit":"cup"}],
		"instructions":["Whisk"],
		"suggestedTags":["Breakfast"],
		"timing":{"prepTimeMinutes":10,"cookTimeMinutes":5,"totalTimeMinutes":15,"timingSource":"explicit"}
	}`
	rec := call(app, http.MethodPost, "/api/recipe/json", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("store %d %s", rec.Code, rec.Body.String())
	}
	var stored struct {
		Recipe struct {
			ID int `json:"id"`
		} `json:"recipe"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stored); err != nil || stored.Recipe.ID == 0 {
		t.Fatalf("id %v %s", err, rec.Body.String())
	}
	id := itoa(int64(stored.Recipe.ID))

	rec = call(app, http.MethodGet, "/api/recipe?letter=p", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"count":1`) || !strings.Contains(rec.Body.String(), `"P"`) || !strings.Contains(rec.Body.String(), "Pancakes") {
		t.Fatalf("list %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe?letter=q", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"count":0`) || !strings.Contains(rec.Body.String(), `"P"`) {
		t.Fatalf("other letter %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe?maxTime=1", "")
	if !strings.Contains(rec.Body.String(), `"count":0`) {
		t.Fatalf("maxTime %s", rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe?minTime=10&maxTime=abc", "")
	if !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("minTime %s", rec.Body.String())
	}

	rec = call(app, http.MethodGet, "/api/recipe/tags", "")
	var tags struct {
		Tags []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"tags"`
		Count int `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tags); err != nil || tags.Count != 1 || tags.Tags[0].Name != "breakfast" {
		t.Fatalf("tags %v %s", err, rec.Body.String())
	}
	tagID := tags.Tags[0].ID
	rec = call(app, http.MethodGet, "/api/recipe?tags="+itoa(int64(tagID)), "")
	if !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("tag filter %s", rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe?tags=99999,nope", "")
	if !strings.Contains(rec.Body.String(), `"count":0`) {
		t.Fatalf("missing tag %s", rec.Body.String())
	}

	rec = call(app, http.MethodGet, "/api/recipe/"+id, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") == "" || !strings.Contains(rec.Body.String(), "Pancakes") {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe/nope", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid recipe ID") {
		t.Fatalf("bad id %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe/99999", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Recipe not found") {
		t.Fatalf("missing %d %s", rec.Code, rec.Body.String())
	}

	rec = call(app, http.MethodPut, "/api/recipe/"+id+"/tags", `{"tagIds":"nope"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "tagIds must be an array") {
		t.Fatalf("bad tags %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPut, "/api/recipe/99999/tags", `{"tagIds":[]}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing tags %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPut, "/api/recipe/"+id+"/tags", `{"tagIds":[`+itoa(int64(tagID))+`, "skip"]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"breakfast"`) {
		t.Fatalf("set tags %d %s", rec.Code, rec.Body.String())
	}

	rec = call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":"`+strings.Repeat("n", 51)+`"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "less than 50") {
		t.Fatalf("long %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":" "}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Tag name is required") {
		t.Fatalf("blank %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":"Soups"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"created":true`) || !strings.Contains(rec.Body.String(), "soups") {
		t.Fatalf("create tag %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Tag struct {
			ID int `json:"id"`
		} `json:"tag"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.Tag.ID == 0 {
		t.Fatal(err)
	}
	rec = call(app, http.MethodPut, "/api/recipe/tags/"+itoa(int64(created.Tag.ID)), `{"name":"Breakfast"}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "already exists") {
		t.Fatalf("conflict %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/tags/nope", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid tag ID") {
		t.Fatalf("bad tag %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/tags/99999", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Tag not found") {
		t.Fatalf("missing tag %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/tags/"+itoa(int64(tagID)), "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"warning":true`) || !strings.Contains(rec.Body.String(), "recipe(s)") {
		t.Fatalf("warn %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/tags/"+itoa(int64(tagID))+"?force=true", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"success":true`) || !strings.Contains(rec.Body.String(), `"removedFromRecipes":1`) {
		t.Fatalf("force %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/tags/"+itoa(int64(created.Tag.ID)), "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Tag deleted successfully") {
		t.Fatalf("unused %d %s", rec.Code, rec.Body.String())
	}

	rec = call(app, http.MethodDelete, "/api/recipe/99999", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete missing %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodDelete, "/api/recipe/"+id, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Recipe deleted successfully") {
		t.Fatalf("delete %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/recipe/"+id, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("after delete %d %s", rec.Code, rec.Body.String())
	}
}

func TestSlideshowListAndBytes(t *testing.T) {
	app := openApp(t)
	rec := call(app, http.MethodGet, "/api/slideshow/images", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"images":[]`) || !strings.Contains(rec.Body.String(), `"count":0`) {
		t.Fatalf("empty %d %s", rec.Code, rec.Body.String())
	}
	if err := os.MkdirAll(app.slideshowDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.slideshowDir(), "pic.jpg"), []byte("original-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := photos.Insert(app.DB, "pic.jpg", "landscape", 8, 4, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	space := "my pic.jpg"
	if _, err := photos.Insert(app.DB, space, "portrait", 4, 8, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	rec = call(app, http.MethodGet, "/api/slideshow/images", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"count":2`) || !strings.Contains(rec.Body.String(), `/api/slideshow/image/my%20pic.jpg`) {
		t.Fatalf("list %d %s", rec.Code, rec.Body.String())
	}

	rec = call(app, http.MethodGet, "/api/slideshow/image/pic.jpg", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "original-bytes" || !strings.Contains(rec.Header().Get("Cache-Control"), "max-age=86400") {
		t.Fatalf("image %d %q %s", rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
	}
	rec = call(app, http.MethodGet, "/api/slideshow/thumbnail/pic.jpg", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "original-bytes" {
		t.Fatalf("thumb fallback %d %q", rec.Code, rec.Body.String())
	}
	if err := os.MkdirAll(app.thumbDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.thumbDir(), "pic.jpg"), []byte("thumb-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec = call(app, http.MethodGet, "/api/slideshow/thumbnail/pic.jpg", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "thumb-bytes" {
		t.Fatalf("thumb %d %q", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/slideshow/image/missing.jpg", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Image not found") {
		t.Fatalf("missing %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodGet, "/api/slideshow/image/..%2Fconfig.json", "")
	if rec.Code == http.StatusOK {
		t.Fatalf("traversal %s", rec.Body.String())
	}

	rec = call(app, http.MethodPost, "/api/slideshow/delete", `{"filenames":[]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "No filenames provided") {
		t.Fatalf("empty delete %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/slideshow/delete", `{"filenames":[1,".hidden","pic.jpg"]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deleted":["pic.jpg"]`) || !strings.Contains(rec.Body.String(), "Invalid filename") || !strings.Contains(rec.Body.String(), "hidden") {
		t.Fatalf("delete %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(app.slideshowDir(), "pic.jpg")); !os.IsNotExist(err) {
		t.Fatalf("file remains %v", err)
	}
	if _, err := os.Stat(filepath.Join(app.thumbDir(), "pic.jpg")); !os.IsNotExist(err) {
		t.Fatalf("thumb remains %v", err)
	}
}

func TestWeatherHandlers(t *testing.T) {
	app := openApp(t)
	hits := 0
	app.HTTP = stubClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if strings.Contains(r.URL.Path, "currentConditions") {
			_, _ = w.Write([]byte(`{"temperature":{"degrees":72.6},"weatherCondition":{"description":{"text":"Sunny"},"type":"CLEAR"},"isDaytime":true}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	writeConfig(t, app, `{"google":{"apiKey":"k"},"modules":{"weather":{"units":"imperial","location":{"latitude":35.6,"longitude":-82.5,"city":"Asheville","state":"NC","country":"US"}}}}`)
	rec := call(app, http.MethodGet, "/api/weather", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"temperature":73`) || !strings.Contains(rec.Body.String(), "Asheville, NC") || !strings.Contains(rec.Body.String(), `"system":"imperial"`) {
		t.Fatalf("weather %d %s", rec.Code, rec.Body.String())
	}
	if hits != 3 {
		t.Fatalf("hits %d", hits)
	}
	rec = call(app, http.MethodGet, "/api/weather", "")
	if rec.Code != http.StatusOK || hits != 3 {
		t.Fatalf("cache %d hits %d %s", rec.Code, hits, rec.Body.String())
	}

	app.HTTP = stubClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	writeConfig(t, app, `{"google":{"apiKey":"k"},"modules":{"weather":{"location":{"latitude":1,"longitude":2,"city":"X"}}}}`)
	rec = call(app, http.MethodGet, "/api/weather", "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Failed to fetch weather data") {
		t.Fatalf("fetch %d %s", rec.Code, rec.Body.String())
	}

	tests := []struct {
		name string
		body string
		code int
		want string
	}{
		{name: "array", body: `[]`, code: http.StatusBadRequest, want: "must be numbers"},
		{name: "missing", body: `{"latitude":1}`, code: http.StatusBadRequest, want: "must be numbers"},
		{name: "text", body: `{"latitude":"35","longitude":1,"city":"A"}`, code: http.StatusBadRequest, want: "must be numbers"},
		{name: "lat range", body: `{"latitude":91,"longitude":0,"city":"A"}`, code: http.StatusBadRequest, want: "between -90 and 90"},
		{name: "lon range", body: `{"latitude":1,"longitude":181,"city":"A"}`, code: http.StatusBadRequest, want: "between -180 and 180"},
		{name: "city", body: `{"latitude":1,"longitude":2,"city":""}`, code: http.StatusBadRequest, want: "city is required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(app, http.MethodPost, "/api/weather/location", tc.body)
			if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
		})
	}

	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	weather.SetCached(weather.CachePath(app.DataDir), 35.6, -82.5, "imperial", weather.Normalized{Units: "imperial"}, time.Hour, now)
	writeConfig(t, app, `{"modules":{"weather":{"location":{"latitude":35.6,"longitude":-82.5,"city":"Asheville"}}}}`)
	rec = call(app, http.MethodPost, "/api/weather/location", `{"latitude":40.71,"longitude":-74.01,"city":"New York","state":"NY","country":"US"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"city":"New York"`) || !strings.Contains(rec.Body.String(), `"success":true`) {
		t.Fatalf("save %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := weather.GetCached(weather.CachePath(app.DataDir), 35.6, -82.5, "imperial", now); ok {
		t.Fatal("old location cache was kept")
	}
	rec = call(app, http.MethodGet, "/api/config", "")
	if !strings.Contains(rec.Body.String(), "New York") || !strings.Contains(rec.Body.String(), "40.71") {
		t.Fatalf("config %s", rec.Body.String())
	}
}

func TestWeatherGeocodeHandlers(t *testing.T) {
	app := openApp(t)
	app.HTTP = stubClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case q.Get("address") == "nowhere":
			_, _ = w.Write([]byte(`{"status":"ZERO_RESULTS","results":[]}`))
		case q.Get("address") == "down":
			w.WriteHeader(http.StatusBadGateway)
		case q.Get("address") == "denied":
			_, _ = w.Write([]byte(`{"status":"REQUEST_DENIED","results":[]}`))
		case q.Get("latlng") == "9,9":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			_, _ = w.Write([]byte(`{"status":"OK","results":[{"formatted_address":"Asheville, NC, USA","address_components":[
				{"long_name":"Asheville","short_name":"Asheville","types":["locality"]},
				{"long_name":"North Carolina","short_name":"NC","types":["administrative_area_level_1"]},
				{"long_name":"United States","short_name":"US","types":["country"]}
			],"geometry":{"location":{"lat":35.6,"lng":-82.55}}}]}`))
		}
	}))

	writeConfig(t, app, `{"google":{"apiKey":""}}`)
	rec := call(app, http.MethodPost, "/api/weather/geocode", `{"address":"Asheville"}`)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Google API key not configured") {
		t.Fatalf("key %d %s", rec.Code, rec.Body.String())
	}
	writeConfig(t, app, `{"google":{"apiKey":"g-test"}}`)

	tests := []struct {
		name string
		body string
		code int
		want string
	}{
		{name: "neither", body: `{}`, code: http.StatusBadRequest, want: "Either address"},
		{name: "array", body: `[]`, code: http.StatusBadRequest, want: "Either address"},
		{name: "blank address", body: `{"address":"  "}`, code: http.StatusBadRequest, want: "non-empty"},
		{name: "address type", body: `{"address":1}`, code: http.StatusBadRequest, want: "non-empty"},
		{name: "bad coords", body: `{"latitude":91,"longitude":0}`, code: http.StatusBadRequest, want: "Invalid coordinates"},
		{name: "coord types", body: `{"latitude":"1","longitude":2}`, code: http.StatusBadRequest, want: "must be numbers"},
		{name: "zero", body: `{"address":"nowhere"}`, code: http.StatusNotFound, want: "No results found"},
		{name: "http", body: `{"address":"down"}`, code: http.StatusBadGateway, want: "Failed to contact Google"},
		{name: "denied", body: `{"address":"denied"}`, code: http.StatusBadGateway, want: "REQUEST_DENIED"},
		{name: "reverse http", body: `{"latitude":9,"longitude":9}`, code: http.StatusNotFound, want: "Could not geocode"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(app, http.MethodPost, "/api/weather/geocode", tc.body)
			if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
		})
	}

	rec = call(app, http.MethodPost, "/api/weather/geocode", `{"address":"Asheville NC"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"type":"forward"`) || !strings.Contains(rec.Body.String(), `"city":"Asheville"`) || !strings.Contains(rec.Body.String(), "35.6") {
		t.Fatalf("forward %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/weather/geocode", `{"latitude":35.6,"longitude":-82.55}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"type":"reverse"`) || !strings.Contains(rec.Body.String(), `"state":"North Carolina"`) || !strings.Contains(rec.Body.String(), "Asheville, NC, USA") {
		t.Fatalf("reverse %d %s", rec.Code, rec.Body.String())
	}
}

func TestGeocodeJobUpdatesPendingPhoto(t *testing.T) {
	app := openApp(t)
	writeConfig(t, app, `{"google":{"apiKey":"g-test"}}`)
	lat, lon := 35.6, -82.5
	id, err := photos.Insert(app.DB, "pending.jpg", "landscape", 10, 8, &lat, &lon, "pending")
	if err != nil {
		t.Fatal(err)
	}
	app.HTTP = stubClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"formatted_address":"Asheville, NC","address_components":[
			{"long_name":"Asheville","short_name":"Asheville","types":["locality"]},
			{"long_name":"North Carolina","short_name":"NC","types":["administrative_area_level_1"]},
			{"long_name":"United States","short_name":"US","types":["country"]}
		]}]}`))
	}))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	app.StartJobs(ctx)

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		status, err := photos.Status(app.DB, id)
		if err == nil && status == "success" {
			var city string
			if err := app.DB.QueryRow(`SELECT city FROM photos WHERE id = ?`, id).Scan(&city); err != nil {
				t.Fatal(err)
			}
			if city != "Asheville" {
				t.Fatalf("city %q", city)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("pending photo was not geocoded")
}

func stubClient(t *testing.T, h http.Handler) *http.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Transport: rewriteTransport{base: base, next: srv.Client().Transport}}
}

type rewriteTransport struct {
	base *url.URL
	next http.RoundTripper
}

func (r rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	u := *clone.URL
	u.Scheme = r.base.Scheme
	u.Host = r.base.Host
	clone.URL = &u
	clone.Host = r.base.Host
	return r.next.RoundTrip(clone)
}
