package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/recipes"
)

const recipeModelJSON = `{"title":"Pancakes","ingredients":[{"item":"flour","amount":"1","unit":"cup"}],"instructions":["Mix"],"suggestedTags":["Breakfast"," breakfast "],"detectedLanguage":null,"timing":{"prepTimeMinutes":10,"cookTimeMinutes":5,"totalTimeMinutes":15,"timingSource":"explicit","timingNotes":null},"servings":"4 servings","equipment":["whisk"],"notes":["Serve warm"]}`

type chatCapture struct {
	mu      sync.Mutex
	bodies  []map[string]any
	gotUA   string
	gotAcc  string
	gotURL  string
	page    string
	status  int
	hangFor time.Duration
}

func (c *chatCapture) handler(w http.ResponseWriter, r *http.Request) {
	if c.hangFor > 0 {
		time.Sleep(c.hangFor)
	}
	if r.Method == http.MethodGet {
		c.mu.Lock()
		c.gotUA = r.Header.Get("User-Agent")
		c.gotAcc = r.Header.Get("Accept")
		c.gotURL = r.URL.String()
		c.mu.Unlock()
		if c.status != 0 {
			http.Error(w, "nope", c.status)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(c.page))
		return
	}
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	c.mu.Lock()
	c.bodies = append(c.bodies, body)
	c.mu.Unlock()
	system := chatSystem(body)
	reply := recipeModelJSON
	switch {
	case strings.HasPrefix(system, "You are an OCR assistant"):
		reply = "OCR PAGE"
	case strings.HasPrefix(system, "You are a recipe detection"):
		reply = `{"recipes":[{"title":"Pancakes","description":"Fluffy"},{"title":"Waffles","description":"Crisp"}]}`
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
	})
}

func (c *chatCapture) serve(t *testing.T, app *App) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(c.handler))
	t.Cleanup(srv.Close)
	old := recipes.ChatCompletionsURL
	recipes.ChatCompletionsURL = srv.URL
	t.Cleanup(func() { recipes.ChatCompletionsURL = old })
	app.HTTP = srv.Client()
}

func TestRecipeCreateImage(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	app := openApp(t)
	writeConfig(t, app, `{"openai":{"apiKey":"sk-test"}}`)
	rec := call(app, http.MethodPost, "/api/recipe/tags/create", `{"name":"italian"}`)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body.String())
	}
	cap := &chatCapture{}
	cap.serve(t, app)
	png := onePNG()
	rec = postMultipart(app, "/api/recipe/create", filePart("file_0", "page.png", png))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"title":"Pancakes"`) || !strings.Contains(body, `"sourceType":"image"`) || !strings.Contains(body, `"equipment":["whisk"]`) || !strings.Contains(body, `"notes":["Serve warm"]`) || !strings.Contains(body, `"tags":[]`) {
		t.Fatalf("%s", body)
	}
	if strings.Count(body, `"name":"breakfast"`) != 2 {
		t.Fatalf("suggested %s", body)
	}
	assertChat(t, cap.bodies[0], "gpt-4o", 4096)
	system := chatSystem(cap.bodies[0])
	if !strings.Contains(system, "JOY OF COOKING") || strings.Contains(system, "TARGETED EXTRACTION") || !strings.Contains(system, "italian") {
		t.Fatal("system prompt")
	}
	if chatUserText(cap.bodies[0]) != "Please extract the recipe from this image. Return the structured JSON data." {
		t.Fatal(chatUserText(cap.bodies[0]))
	}
	if !strings.Contains(chatImage(cap.bodies[0]), "data:image/png;base64,") || !strings.HasSuffix(chatImage(cap.bodies[0]), "|high") {
		t.Fatal(chatImage(cap.bodies[0]))
	}
	var n int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM recipe_tags`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("links %d %v", n, err)
	}
	var source, equipment, notes string
	var prep, cook, total int
	err := app.DB.QueryRow(`SELECT source_type, equipment, notes, prep_time_minutes, cook_time_minutes, total_time_minutes FROM recipes WHERE title = 'Pancakes'`).Scan(&source, &equipment, &notes, &prep, &cook, &total)
	if err != nil || source != "image" || equipment != `["whisk"]` || notes != `["Serve warm"]` || prep != 10 || cook != 5 || total != 15 {
		t.Fatalf("%s %s %s %d %d %d %v", source, equipment, notes, prep, cook, total, err)
	}
}

func TestRecipeCreateModes(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	app := openApp(t)
	writeConfig(t, app, `{"openai":{"apiKey":"sk-test","model":"gpt-test"}}`)
	cap := &chatCapture{}
	cap.serve(t, app)
	png := onePNG()
	rec := postMultipart(app, "/api/recipe/create",
		filePart("file_1", "b.png", png),
		filePart("file_0", "a.png", png),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("multi %d %s", rec.Code, rec.Body.String())
	}
	assertChat(t, cap.bodies[0], "gpt-test", 8192)
	if chatUserText(cap.bodies[0]) != "Please extract the recipe from these 2 images. They are pages of the same recipe in order. Combine all information into a single complete recipe." {
		t.Fatal(chatUserText(cap.bodies[0]))
	}

	before := recipeCount(t, app)
	rec = postMultipart(app, "/api/recipe/create",
		fieldPart("detectOnly", "true"),
		filePart("file_0", "a.png", png),
		filePart("file_1", "b.jpg", png),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("detect %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"multipleRecipes":true`) || !strings.Contains(body, `"extractedText":"OCR PAGE"`) || !strings.Contains(body, `"title":"Waffles"`) {
		t.Fatalf("%s", body)
	}
	if recipeCount(t, app) != before {
		t.Fatal("detect stored a recipe")
	}
	if !strings.HasPrefix(chatSystem(cap.bodies[1]), "You are an OCR assistant") || !strings.HasPrefix(chatSystem(cap.bodies[2]), "You are a recipe detection") {
		t.Fatal("detect order")
	}

	rec = postMultipart(app, "/api/recipe/create",
		fieldPart("selectedRecipe", "Pancakes"),
		filePart("file_0", "recipe.txt", []byte("Grandma pancakes with flour and milk and eggs, then mix and cook until set.")),
	)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sourceType":"text"`) {
		t.Fatalf("text %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(chatSystem(cap.bodies[3]), "TARGETED EXTRACTION") || !strings.Contains(chatSystem(cap.bodies[3]), "Pancakes") {
		t.Fatal("targeted text")
	}

	rec = postMultipart(app, "/api/recipe/create",
		fieldPart("extractedText", "A long extracted recipe about pancakes with flour, milk, eggs, and a pan, mixed and cooked."),
		fieldPart("selectedRecipe", "Pancakes"),
	)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sourceType":"image"`) || !strings.Contains(rec.Body.String(), `"equipment":["whisk"]`) {
		t.Fatalf("extracted %d %s", rec.Code, rec.Body.String())
	}
	var source string
	if err := app.DB.QueryRow(`SELECT source_type FROM recipes WHERE id = (SELECT MAX(id) FROM recipes)`).Scan(&source); err != nil || source != "image" {
		t.Fatalf("extracted source %s %v", source, err)
	}
}

func TestRecipeCreateValidation(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	app := openApp(t)
	png := onePNG()
	rec := postMultipart(app, "/api/recipe/create")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"No file provided"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("empty %d %s", rec.Code, rec.Body.String())
	}
	rec = postMultipart(app, "/api/recipe/create",
		filePart("file_0", "a.png", png),
		filePart("file_1", "b.png", png),
		filePart("file_2", "c.png", png),
		filePart("file_3", "d.png", png),
	)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Too many files. Maximum 3 images allowed.") {
		t.Fatalf("many %d %s", rec.Code, rec.Body.String())
	}
	rec = postMultipart(app, "/api/recipe/create",
		filePart("file_0", "a.jpg", png),
		filePart("file_1", "b.txt", []byte("text")),
	)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Cannot mix image and text files. Upload either images OR a text file.") {
		t.Fatalf("mix %d %s", rec.Code, rec.Body.String())
	}
	rec = postMultipart(app, "/api/recipe/create", filePart("file_0", "a.gif", png))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `Invalid file type for \"a.gif\". Allowed: .jpg, .jpeg, .png, .txt`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("type %d %s", rec.Code, rec.Body.String())
	}
}

func TestRecipeCreateFromURL(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	app := openApp(t)
	writeConfig(t, app, `{"openai":{"apiKey":"sk-test","model":"gpt-test"}}`)
	page := `<html><script type="application/ld+json">{"@type":"Recipe","name":"Pancakes","recipeIngredient":["1 cup barley flour for this imported page"],"recipeInstructions":["Stir the barley until the batter is smooth and ready."]}</script></html>`
	cap := &chatCapture{page: page}
	srv := httptest.NewServer(http.HandlerFunc(cap.handler))
	t.Cleanup(srv.Close)
	oldURL := recipes.ChatCompletionsURL
	recipes.ChatCompletionsURL = srv.URL
	t.Cleanup(func() { recipes.ChatCompletionsURL = oldURL })
	rec := call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"`+srv.URL+`/recipe","selectedRecipe":"Pancakes"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"sourceType":"url"`) || !strings.Contains(rec.Body.String(), `"equipment":["whisk"]`) || !strings.Contains(rec.Body.String(), `"notes":["Serve warm"]`) {
		t.Fatalf("%s", rec.Body.String())
	}
	if cap.gotUA != "Glance Recipe Parser/1.0" || cap.gotAcc != "text/html, text/plain, application/json, */*" {
		t.Fatalf("headers %q %q", cap.gotUA, cap.gotAcc)
	}
	if cap.gotURL != "/recipe" {
		t.Fatal(cap.gotURL)
	}
	user := chatUserText(cap.bodies[0])
	if !strings.Contains(user, "1 cup barley flour") || !strings.Contains(chatSystem(cap.bodies[0]), "TARGETED EXTRACTION") {
		t.Fatalf("prompt %s", user)
	}
	var source, notes string
	if err := app.DB.QueryRow(`SELECT source_type, notes FROM recipes WHERE title = 'Pancakes'`).Scan(&source, &notes); err != nil || source != "url" || notes != `["Serve warm"]` {
		t.Fatalf("%s %s %v", source, notes, err)
	}

	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"URL is required"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("missing %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"ftp://example.com/a"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid URL. Must be http or https.") {
		t.Fatalf("ftp %d %s", rec.Code, rec.Body.String())
	}
}

func TestRecipeURLFailures(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	short := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><p>hi</p></html>"))
	}))
	defer short.Close()
	missing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer missing.Close()

	app := openApp(t)
	rec := call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"`+short.URL+`"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Could not extract recipe content from URL. The page may require JavaScript to load content.") {
		t.Fatalf("short %d %s", rec.Code, rec.Body.String())
	}
	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"`+missing.URL+`"}`)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Failed to fetch URL: Not Found") {
		t.Fatalf("404 %d %s", rec.Code, rec.Body.String())
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"http://`+addr+`/recipe"}`)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Failed to fetch URL:") {
		t.Fatalf("refused %d %s", rec.Code, rec.Body.String())
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("pancake batter and flour ", 8)))
	}))
	defer slow.Close()
	oldWait := urlFetchTimeout
	urlFetchTimeout = 40 * time.Millisecond
	t.Cleanup(func() { urlFetchTimeout = oldWait })
	rec = call(app, http.MethodPost, "/api/recipe/create-from-url", `{"url":"`+slow.URL+`"}`)
	if rec.Code != http.StatusRequestTimeout || !strings.Contains(rec.Body.String(), "Request timed out. The URL took too long to respond.") {
		t.Fatalf("timeout %d %s", rec.Code, rec.Body.String())
	}

	plain := openApp(t)
	writeConfig(t, plain, `{}`)
	okPage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("pancake batter and flour ", 8)))
	}))
	defer okPage.Close()
	rec = call(plain, http.MethodPost, "/api/recipe/create-from-url", `{"url":"`+okPage.URL+`"}`)
	want := "OpenAI API key not configured. Set openai.apiKey in config.json or OPENAI_API_KEY environment variable."
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("key %d %s", rec.Code, rec.Body.String())
	}
}

func onePNG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func recipeCount(t *testing.T, app *App) int {
	t.Helper()
	var n int
	if err := app.DB.QueryRow(`SELECT COUNT(*) FROM recipes`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func assertChat(t *testing.T, body map[string]any, model string, max int) {
	t.Helper()
	if body["model"] != model || int(body["max_tokens"].(float64)) != max {
		t.Fatalf("model %v max %v", body["model"], body["max_tokens"])
	}
}

func chatSystem(body map[string]any) string {
	msgs := body["messages"].([]any)
	return msgs[0].(map[string]any)["content"].(string)
}

func chatUserText(body map[string]any) string {
	msgs := body["messages"].([]any)
	user := msgs[1].(map[string]any)["content"]
	switch c := user.(type) {
	case string:
		return c
	case []any:
		return c[0].(map[string]any)["text"].(string)
	default:
		return ""
	}
}

func chatImage(body map[string]any) string {
	msgs := body["messages"].([]any)
	parts := msgs[1].(map[string]any)["content"].([]any)
	iu := parts[1].(map[string]any)["image_url"].(map[string]any)
	return iu["url"].(string) + "|" + iu["detail"].(string)
}
