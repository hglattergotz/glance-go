package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

type rejectTrip struct{ t *testing.T }

func (r rejectTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	r.t.Errorf("unexpected request %s %s", req.Method, req.URL)
	return nil, errors.New("no network")
}

func TestStoreRecipeJSON(t *testing.T) {
	app := openApp(t)
	app.HTTP = &http.Client{Transport: rejectTrip{t}}
	writeConfig(t, app, `{"openai":{"apiKey":"sk-test-recipe-agent-secret","model":"gpt-test"}}`)

	rec := call(app, http.MethodPost, "/api/recipe/create", `{"title":"Soup"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "No file provided") {
		t.Fatalf("file create %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "URL is required") {
		t.Fatalf("missing url %d %s", rec.Code, rec.Body.String())
	}

	rec = call(app, http.MethodPost, "/api/recipe/json", `{"url":"http://127.0.0.1:1/secret-page"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "title") {
		t.Fatalf("missing title %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/json", `{"title":"Soup","instructions":[]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "ingredients") {
		t.Fatalf("missing ingredients %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/json", `[]`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "JSON object") {
		t.Fatalf("array %d %s", rec.Code, rec.Body.String())
	}

	body := `{
		"title":"Pancakes",
		"ingredients":[{"item":"flour","amount":"1","unit":"cup"}],
		"instructions":["Whisk together\n**1 cup flour**"],
		"suggestedTags":["Breakfast","breakfast"],
		"servings":"4 servings",
		"equipment":["whisk"],
		"notes":["Serve warm"],
		"url":"http://127.0.0.1:1/nope",
		"timing":{"prepTimeMinutes":10,"cookTimeMinutes":5,"totalTimeMinutes":15,"timingSource":"explicit"}
	}`
	rec = call(app, http.MethodPost, "/api/recipe/json", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("store %d %s", rec.Code, rec.Body.String())
	}
	stored := rec.Body.String()
	if strings.Contains(stored, "sk-test-recipe-agent-secret") || strings.Contains(stored, "gpt-test") {
		t.Fatalf("secret leaked: %s", stored)
	}
	for _, want := range []string{`"success":true`, `"title":"Pancakes"`, `"sourceType":"text"`, `"name":"breakfast"`, `"equipment":["whisk"]`, `"notes":["Serve warm"]`} {
		if !strings.Contains(stored, want) {
			t.Errorf("missing %s in %s", want, stored)
		}
	}
	if strings.Count(stored, `"name":"breakfast"`) != 1 {
		t.Fatalf("duplicate tag: %s", stored)
	}
	var source, equipment, notes string
	if err := app.DB.QueryRow(`SELECT source_type, equipment, notes FROM recipes WHERE title = 'Pancakes'`).Scan(&source, &equipment, &notes); err != nil {
		t.Fatal(err)
	}
	if source != "text" || equipment != `["whisk"]` || notes != `["Serve warm"]` {
		t.Fatalf("row %s %s %s", source, equipment, notes)
	}

	rec = call(app, http.MethodPut, "/api/recipe/1", `{"title":"Renamed","tagIds":[]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Renamed"`) || !strings.Contains(rec.Body.String(), `"name":"breakfast"`) {
		t.Fatalf("PUT ignored tagIds %d %s", rec.Code, rec.Body.String())
	}
}

func TestStoreRecipeJSONTooLarge(t *testing.T) {
	app := openApp(t)
	body := `{"title":"` + strings.Repeat("a", (1<<20)+1) + `"}`
	rec := call(app, http.MethodPost, "/api/recipe/json", body)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "1MB") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
