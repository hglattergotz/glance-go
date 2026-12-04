package recipes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestOpenAIPayloads(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	var auths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("json %v", err)
		}
		mu.Lock()
		bodies = append(bodies, body)
		auths = append(auths, r.Header.Get("Authorization"))
		system := systemOf(body)
		mu.Unlock()
		reply := recipeReply
		switch {
		case strings.HasPrefix(system, "You are an OCR assistant"):
			reply = "PAGE ONE"
		case strings.HasPrefix(system, "You are a recipe detection"):
			reply = `{"recipes":[{"title":"Pancakes","description":"Fluffy"},{"title":" Waffles ","description":"Crisp"}]}`
		case strings.Contains(system, "not-json"):
			reply = "not json"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
		})
	}))
	defer srv.Close()
	caller := Caller{
		HTTP:     srv.Client(),
		URL:      srv.URL,
		Settings: Settings{APIKey: "sk-test", Model: "gpt-test"},
	}
	ctx := context.Background()
	img := Image{MIME: "image/png", Base64: "aaaa"}
	img2 := Image{MIME: "image/jpeg", Base64: "bbbb"}

	det, err := caller.DetectImages(ctx, []Image{img, img2})
	if err != nil {
		t.Fatal(err)
	}
	if det.ExtractedText != "PAGE ONE" || !det.MultipleRecipes || len(det.Recipes) != 2 || det.Recipes[1].Title != "Waffles" {
		t.Fatalf("%+v", det)
	}
	parsed, err := caller.ParseImage(ctx, img, []string{"italian"})
	if err != nil || parsed.Title != "Pancakes" || len(parsed.Equipment) != 1 || parsed.Equipment[0] != "whisk" {
		t.Fatalf("%+v %v", parsed, err)
	}
	if _, err := caller.ParseImages(ctx, []Image{img, img2}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := caller.ParseText(ctx, "boil water", []string{"italian"}, "Pancakes"); err != nil {
		t.Fatal(err)
	}
	bad := Caller{HTTP: srv.Client(), URL: srv.URL, Settings: Settings{APIKey: "sk-test", Model: "gpt-test"}}
	_ = bad
	unknown, err := caller.DetectText(ctx, "```not json```")
	if err != nil {
		t.Fatal(err)
	}
	// The stub returns recipe JSON unless the system prompt is detection.
	// Force a bad detection body.
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": "not json"}}},
		})
	})
	unknown, err = caller.DetectText(ctx, "page")
	if err != nil || unknown.MultipleRecipes || len(unknown.Recipes) != 1 || unknown.Recipes[0].Title != "Unknown Recipe" || unknown.Recipes[0].Description != "Could not detect recipe title" {
		t.Fatalf("%+v %v", unknown, err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) < 4 {
		t.Fatalf("calls %d", len(bodies))
	}
	if auths[0] != "Bearer sk-test" {
		t.Fatal(auths[0])
	}
	assertChat(t, bodies[0], "gpt-test", maxOCR)
	if systemOf(bodies[0]) != ocrSystem {
		t.Fatal("ocr system")
	}
	if userText(bodies[0]) != ocrUser {
		t.Fatal(userText(bodies[0]))
	}
	urls := imageURLs(bodies[0])
	if len(urls) != 2 || !strings.HasPrefix(urls[0], "data:image/png;base64,aaaa|high") || !strings.HasPrefix(urls[1], "data:image/jpeg;base64,bbbb|high") {
		t.Fatal(urls)
	}
	assertChat(t, bodies[1], "gpt-test", maxDetect)
	if systemOf(bodies[1]) != DetectionPrompt() || userText(bodies[1]) != detectionUser("PAGE ONE") {
		t.Fatal("detection prompt")
	}
	assertChat(t, bodies[2], "gpt-test", maxSingle)
	if systemOf(bodies[2]) != SystemPrompt([]string{"italian"}) || userText(bodies[2]) != singleImageUser {
		t.Fatal("single image prompt")
	}
	assertChat(t, bodies[3], "gpt-test", maxMulti)
	if systemOf(bodies[3]) != MultiImageSystemPrompt(nil, 2) || userText(bodies[3]) != multiImageUser(2) {
		t.Fatal("multi prompt")
	}
	assertChat(t, bodies[4], "gpt-test", maxText)
	if systemOf(bodies[4]) != TargetedPrompt([]string{"italian"}, "Pancakes") || userText(bodies[4]) != textUser("boil water") {
		t.Fatal("text prompt")
	}
}

func TestOpenAIErrors(t *testing.T) {
	if _, err := Resolve("", ""); err == nil || err.Error() != "OpenAI API key not configured. Set openai.apiKey in config.json or OPENAI_API_KEY environment variable." {
		t.Fatal(err)
	}
	settings, err := Resolve("sk", "")
	if err != nil || settings.Model != "gpt-4o" {
		t.Fatal(settings, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":""}}]}`))
	}))
	defer srv.Close()
	_, err = (Caller{HTTP: srv.Client(), URL: srv.URL, Settings: settings}).DetectText(context.Background(), "x")
	if err == nil || err.Error() != "No response from OpenAI" {
		t.Fatal(err)
	}
}

func assertChat(t *testing.T, body map[string]any, model string, max int) {
	t.Helper()
	if body["model"] != model {
		t.Fatalf("model %v", body["model"])
	}
	if int(body["max_tokens"].(float64)) != max {
		t.Fatalf("max %v", body["max_tokens"])
	}
	temp := body["temperature"].(float64)
	if temp < 0.099 || temp > 0.101 {
		t.Fatalf("temp %v", temp)
	}
	keys := 0
	for range body {
		keys++
	}
	if keys != 4 {
		t.Fatalf("keys %v", body)
	}
}

func systemOf(body map[string]any) string {
	msgs := body["messages"].([]any)
	return msgs[0].(map[string]any)["content"].(string)
}

func userText(body map[string]any) string {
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

func imageURLs(body map[string]any) []string {
	msgs := body["messages"].([]any)
	parts := msgs[1].(map[string]any)["content"].([]any)
	var out []string
	for _, part := range parts[1:] {
		m := part.(map[string]any)
		iu := m["image_url"].(map[string]any)
		out = append(out, iu["url"].(string)+"|"+iu["detail"].(string))
	}
	return out
}

const recipeReply = `{"title":"Pancakes","ingredients":[{"item":"flour","amount":"1","unit":"cup"}],"instructions":["Mix"],"suggestedTags":["Breakfast"],"timing":{"prepTimeMinutes":10,"cookTimeMinutes":5,"totalTimeMinutes":15,"timingSource":"explicit"},"servings":"4 servings","equipment":["whisk"],"notes":["Serve warm"]}`
