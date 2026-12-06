package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hglattergotz/glance-go/internal/api"
	"github.com/hglattergotz/glance-go/internal/recipes"
)

const formedRecipe = `{
  "title": "Tomato Soup",
  "ingredients": [{"item": "stock", "amount": "2", "unit": "cups"}],
  "instructions": ["Simmer the stock"],
  "suggestedTags": ["soup", "salt, pepper"],
  "equipment": ["pot"],
  "notes": ["plus cooling"],
  "servings": "4 bowls"
}`

const secretKey = "sk-test-recipe-agent-secret"

func TestRecipeHelpAndPrompt(t *testing.T) {
	code, stdout, stderr := runCLI([]string{"recipe", "--help"}, nil)
	if code != 0 {
		t.Fatalf("exit %d stderr %s", code, stderr)
	}
	for _, want := range []string{"glance recipe prompt", recipes.MinimalExample, "tagIds", "one transaction", "POST /api/recipe/json", "does not call OpenAI"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("recipe help missing %q", want)
		}
	}
	code, stdout, stderr = runCLI([]string{"recipe", "create", "--help"}, nil)
	if code != 0 {
		t.Fatalf("create help exit %d %s", code, stderr)
	}
	for _, want := range []string{"glance recipe prompt", recipes.MinimalExample, "does not call OpenAI", "/api/recipe/json", "Primary path"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("create help missing %q", want)
		}
	}
	code, stdout, stderr = runCLI([]string{"recipe", "update", "--help"}, nil)
	if code != 0 {
		t.Fatalf("update help exit %d %s", code, stderr)
	}
	for _, want := range []string{"tagIds", "one transaction", "prepTimeMinutes", "tagIds must be an array of numbers", "PUT /api/recipe/"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("update help missing %q", want)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"openai":{"apiKey":"`+secretKey+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "prompt"}, nil)
	if code != 0 || strings.TrimSuffix(stdout, "\n") != recipes.IngestionPrompt() {
		t.Fatalf("prompt exit %d stdout mismatch stderr %s", code, stderr)
	}
	if strings.Contains(stdout, secretKey) || strings.Contains(stderr, secretKey) {
		t.Fatal("prompt printed a secret")
	}
	code, _, stderr = runCLI([]string{"recipe"}, nil)
	if code != 2 || !strings.Contains(stderr, "search") || !strings.Contains(stderr, "prompt") {
		t.Fatalf("usage exit %d stderr %s", code, stderr)
	}
}

func TestRecipeCreateSearchUpdate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"openai":{"apiKey":"`+secretKey+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCLIIn([]string{"--data-dir", dir, "recipe", "create"}, strings.NewReader(formedRecipe), nil)
	if code != 0 {
		t.Fatalf("create exit %d stderr %s stdout %s", code, stderr, stdout)
	}
	if strings.Contains(stdout, secretKey) || strings.Contains(stderr, secretKey) {
		t.Fatalf("secret leaked stdout %s stderr %s", stdout, stderr)
	}
	created := decodeRecipe(t, stdout)
	if created.Title != "Tomato Soup" || created.SourceType != "text" || len(created.Tags) != 2 {
		t.Fatalf("%+v", created)
	}
	if created.Tags[0].Name != "salt, pepper" || created.Tags[1].Name != "soup" {
		t.Fatalf("tags %+v", created.Tags)
	}

	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "search"}, nil)
	if code != 0 || stderr != "" {
		t.Fatalf("list exit %d stderr %s stdout %s", code, stderr, stdout)
	}
	hits := decodeHits(t, stdout)
	if len(hits) != 1 || hits[0].ID != created.ID || hits[0].Title != "Tomato Soup" || len(hits[0].Tags) != 2 || hits[0].Tags[0].Name != "salt, pepper" {
		t.Fatalf("hits %+v", hits)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout), `{"id":`) {
		t.Fatalf("line %s", stdout)
	}

	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "search", "STOCK"}, nil)
	if code != 0 || len(decodeHits(t, stdout)) != 1 {
		t.Fatalf("body search exit %d stdout %s stderr %s", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "search", "simmer", "the"}, nil)
	if code != 0 || len(decodeHits(t, stdout)) != 1 || decodeHits(t, stdout)[0].Title != "Tomato Soup" {
		t.Fatalf("multiword search exit %d stdout %s stderr %s", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "search", "salt, pepper"}, nil)
	if code != 0 || strings.TrimSpace(stdout) != "" {
		t.Fatalf("tag search should miss stdout %q stderr %s", stdout, stderr)
	}

	code, stdout, stderr = runCLIIn([]string{"--data-dir", dir, "recipe", "update", "1", "--file", writeTemp(t, `{"title":"Weeknight Soup","prepTimeMinutes":0,"cookTimeMinutes":"45 min","equipment":"nope"}`)}, nil, nil)
	if code != 0 {
		t.Fatalf("update exit %d stderr %s", code, stderr)
	}
	updated := decodeRecipe(t, stdout)
	if updated.Title != "Weeknight Soup" || updated.PrepTimeMinutes != nil || updated.CookTimeMinutes == nil || *updated.CookTimeMinutes != 45 {
		t.Fatalf("%+v", updated)
	}
	if updated.TimingSource == nil || *updated.TimingSource != "manual" || len(updated.Equipment) != 0 || len(updated.Ingredients) != 1 {
		t.Fatalf("fields %+v", updated)
	}
	if len(updated.Tags) != 2 {
		t.Fatalf("tags changed %+v", updated.Tags)
	}

	code, stdout, stderr = runCLIIn([]string{"--data-dir", dir, "recipe", "update", "1"}, strings.NewReader(`{"title":"Nope","tagIds":"soup"}`), nil)
	if code == 0 || !strings.Contains(stderr, "tagIds must be an array of numbers") {
		t.Fatalf("bad tags exit %d stderr %s stdout %s", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI([]string{"--data-dir", dir, "recipe", "search", "Weeknight"}, nil)
	if code != 0 || len(decodeHits(t, stdout)) != 1 {
		t.Fatalf("title changed after rejected update stdout %s stderr %s", stdout, stderr)
	}

	tagID := updated.Tags[1].ID
	code, stdout, stderr = runCLIIn([]string{"--data-dir", dir, "recipe", "update", "1"}, strings.NewReader(`{"tagIds":[`+itoa(tagID)+`]}`), nil)
	if code != 0 {
		t.Fatalf("retag exit %d stderr %s", code, stderr)
	}
	retagged := decodeRecipe(t, stdout)
	if retagged.Title != "Weeknight Soup" || len(retagged.Tags) != 1 || retagged.Tags[0].ID != tagID {
		t.Fatalf("retag %+v", retagged)
	}

	code, _, stderr = runCLIIn([]string{"--data-dir", dir, "recipe", "create"}, strings.NewReader(`{"url":"http://127.0.0.1:1/nope"}`), nil)
	if code == 0 || !strings.Contains(stderr, "title") {
		t.Fatalf("missing title exit %d stderr %s", code, stderr)
	}
	code, _, stderr = runCLIIn([]string{"--data-dir", dir, "recipe", "update", "99"}, strings.NewReader(`{}`), nil)
	if code == 0 || !strings.Contains(stderr, "Recipe not found") {
		t.Fatalf("missing exit %d stderr %s", code, stderr)
	}
}

func TestRecipeCreatePostsToServer(t *testing.T) {
	serverDir := t.TempDir()
	app, err := api.Open(serverDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	app.HTTP = &http.Client{Transport: rejectTrip{t: t}}
	if err := os.WriteFile(filepath.Join(serverDir, "config.json"), []byte(`{"openai":{"apiKey":"`+secretKey+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app)
	t.Cleanup(srv.Close)

	local := t.TempDir()
	code, stdout, stderr := runCLIIn([]string{"--data-dir", local, "recipe", "create", "--url", srv.URL}, strings.NewReader(formedRecipe), nil)
	if code != 0 {
		t.Fatalf("remote create exit %d stderr %s stdout %s", code, stderr, stdout)
	}
	if strings.Contains(stdout, secretKey) || strings.Contains(stderr, secretKey) {
		t.Fatalf("secret leaked")
	}
	if _, err := os.Stat(filepath.Join(local, "glance.db")); !os.IsNotExist(err) {
		t.Fatalf("local database written: %v", err)
	}
	created := decodeRecipe(t, stdout)
	if created.ID == 0 || created.SourceType != "text" || created.Title != "Tomato Soup" {
		t.Fatalf("%+v", created)
	}

	code, stdout, stderr = runCLIIn([]string{"--data-dir", local, "recipe", "update", "--url", srv.URL, "1"}, strings.NewReader(`{"title":"Remote Soup","tagIds":[]}`), nil)
	if code != 0 {
		t.Fatalf("remote update exit %d stderr %s", code, stderr)
	}
	updated := decodeRecipe(t, stdout)
	if updated.Title != "Remote Soup" || len(updated.Tags) != 0 {
		t.Fatalf("%+v", updated)
	}
	if _, err := os.Stat(filepath.Join(local, "glance.db")); !os.IsNotExist(err) {
		t.Fatalf("local database written on update: %v", err)
	}
}

func TestRecipeDatabasePathOverride(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	dbPath := filepath.Join(dir, "custom.db")
	code, stdout, stderr := runCLIIn([]string{"--data-dir", other, "recipe", "create"}, strings.NewReader(recipes.MinimalExample), env("DATABASE_PATH", dbPath))
	if code != 0 {
		t.Fatalf("exit %d stderr %s stdout %s", code, stderr, stdout)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(other, "glance.db")); !os.IsNotExist(err) {
		t.Fatalf("default database written: %v", err)
	}
}

type recipeView struct {
	ID              int        `json:"id"`
	Title           string     `json:"title"`
	SourceType      string     `json:"sourceType"`
	Ingredients     []struct{} `json:"ingredients"`
	PrepTimeMinutes *int       `json:"prepTimeMinutes"`
	CookTimeMinutes *int       `json:"cookTimeMinutes"`
	TimingSource    *string    `json:"timingSource"`
	Equipment       []string   `json:"equipment"`
	Tags            []hitTag   `json:"tags"`
}

type hitLine struct {
	ID    int      `json:"id"`
	Title string   `json:"title"`
	Tags  []hitTag `json:"tags"`
}

type hitTag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func decodeRecipe(t *testing.T, stdout string) recipeView {
	t.Helper()
	var rec recipeView
	if err := json.Unmarshal([]byte(stdout), &rec); err != nil {
		t.Fatalf("decode %v %s", err, stdout)
	}
	return rec
}

func decodeHits(t *testing.T, stdout string) []hitLine {
	t.Helper()
	var out []hitLine
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		if line == "" {
			continue
		}
		var hit hitLine
		if err := json.Unmarshal([]byte(line), &hit); err != nil {
			t.Fatalf("hit %v %s", err, line)
		}
		out = append(out, hit)
	}
	return out
}

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "recipe.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

type rejectTrip struct{ t *testing.T }

func (r rejectTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	r.t.Errorf("unexpected request %s %s", req.Method, req.URL)
	return nil, errStop
}

var errStop = errString("no network")

type errString string

func (e errString) Error() string { return string(e) }
