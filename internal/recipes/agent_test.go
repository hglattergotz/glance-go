package recipes

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentTextIncludesPromptAndShape(t *testing.T) {
	if IngestionPrompt() != SystemPrompt(nil) {
		t.Fatal("ingestion prompt drifted from the empty-tag system prompt")
	}
	text := AgentText()
	if !strings.Contains(text, IngestionPrompt()) {
		t.Fatal("prompt missing from agent text")
	}
	if !strings.Contains(text, MinimalExample) {
		t.Fatal("example missing")
	}
	for _, want := range []string{
		"glance recipe search",
		"POST /api/recipe/json",
		"create-from-url",
		"does not call OpenAI",
		"tagIds",
		"one transaction",
		"JOY OF COOKING STYLE",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("agent text missing %q", want)
		}
	}
	if strings.Contains(text, "sk-") {
		t.Fatal("agent text should not look like a secret")
	}
}

func TestFieldsFromMapUsesJSONNumbers(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(`{"prepTimeMinutes":0,"cookTimeMinutes":"45 min","equipment":"nope","title":"Soup"}`))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		t.Fatal(err)
	}
	fields := FieldsFromMap(obj)
	if fields.Prep != nil || fields.Cook == nil || *fields.Cook != 45 || !fields.AnyTiming {
		t.Fatalf("%+v", fields)
	}
	if fields.Equipment == nil || len(*fields.Equipment) != 0 {
		t.Fatalf("equipment %+v", fields.Equipment)
	}
	if fields.Title == nil || *fields.Title != "Soup" {
		t.Fatalf("title %v", fields.Title)
	}
}
