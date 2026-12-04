package recipes

import "testing"

func TestParseOpenAIResponse(t *testing.T) {
	raw := "```json\n" + `{
		"title": " Soup ",
		"ingredients": [{"item": "stock", "amount": "1", "unit": "cup"}, {"item": "  ", "amount": ""}],
		"instructions": [" Simmer ", ""],
		"suggestedTags": ["Soup", " winter "],
		"detectedLanguage": "es",
		"servings": " 4 ",
		"equipment": ["pot"],
		"notes": ["keep"],
		"timing": {"prepTimeMinutes": "10 min", "cookTimeMinutes": 20, "timingSource": "nope"}
	}` + "\n```"
	got, err := ParseOpenAIResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Soup" || len(got.Ingredients) != 1 || got.Ingredients[0].item != "stock" {
		t.Fatalf("recipe %+v", got)
	}
	if len(got.Instructions) != 1 || got.Instructions[0] != "Simmer" {
		t.Fatalf("steps %v", got.Instructions)
	}
	if len(got.SuggestedTags) != 2 || got.SuggestedTags[0] != "soup" || got.SuggestedTags[1] != "winter" {
		t.Fatalf("tags %v", got.SuggestedTags)
	}
	if got.TimingSource != "calculated" || got.TotalTimeMinutes == nil || *got.TotalTimeMinutes != 30 {
		t.Fatalf("timing source %s total %v", got.TimingSource, got.TotalTimeMinutes)
	}
	if got.PrepTimeMinutes == nil || *got.PrepTimeMinutes != 10 {
		t.Fatalf("prep %v", got.PrepTimeMinutes)
	}
	if got.Servings == nil || *got.Servings != "4" {
		t.Fatalf("servings %v", got.Servings)
	}
}

func TestParseKeepsExplicitSourceWithoutDerivedTotal(t *testing.T) {
	raw := `{"title":"T","ingredients":[],"instructions":[],"timing":{"prepTimeMinutes":10,"cookTimeMinutes":5,"timingSource":"explicit"}}`
	got, err := ParseOpenAIResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.TimingSource != "explicit" || got.TotalTimeMinutes != nil {
		t.Fatalf("source %s total %v", got.TimingSource, got.TotalTimeMinutes)
	}
}

func TestParseRejectsNegativeTime(t *testing.T) {
	raw := `{"title":"T","ingredients":[],"instructions":[],"timing":{"prepTimeMinutes":-3}}`
	got, err := ParseOpenAIResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.PrepTimeMinutes != nil || got.TimingSource != "unavailable" {
		t.Fatalf("%+v", got)
	}
}

func TestParseRequiresTitle(t *testing.T) {
	if _, err := ParseOpenAIResponse(`{"ingredients":[],"instructions":[]}`); err == nil {
		t.Fatal("expected error")
	}
}
