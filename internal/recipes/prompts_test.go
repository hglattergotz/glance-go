package recipes

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPromptsMatchNode(t *testing.T) {
	raw, err := os.ReadFile("testdata/prompts.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		got  string
		key  string
	}{
		{"base", SystemPrompt(nil), "base"},
		{"empty", SystemPrompt([]string{}), "empty"},
		{"tags", SystemPrompt([]string{"italian", "soup"}), "tags"},
		{"multi", MultiImageSystemPrompt([]string{"italian"}, 3), "multi"},
		{"multi default", MultiImageSystemPrompt(nil, 2), "multiDefault"},
		{"detect", DetectionPrompt(), "detect"},
		{"target", TargetedPrompt(nil, "Waffles"), "target"},
		{"target quote", TargetedPrompt([]string{"italian"}, `Say "hi"`), "targetQuote"},
		{"no target", TargetedPrompt([]string{"italian"}, ""), "noTarget"},
		{"empty target", TargetedPrompt([]string{"italian"}, ""), "noTargetEmpty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sameText(t, tc.got, want[tc.key])
		})
	}
	if ocrSystem != "You are an OCR assistant. Extract ALL text from the provided image(s) exactly as written. Preserve formatting, line breaks, and structure. Return the raw text only." {
		t.Fatal("ocr system")
	}
	if ocrUser != "Please extract all text from these images. Return the complete text content." {
		t.Fatal("ocr user")
	}
	if singleImageUser != "Please extract the recipe from this image. Return the structured JSON data." {
		t.Fatal("single user")
	}
	if multiImageUser(2) != "Please extract the recipe from these 2 images. They are pages of the same recipe in order. Combine all information into a single complete recipe." {
		t.Fatal(multiImageUser(2))
	}
	if detectionUser("Soup") != "Please identify all recipes in this content:\n\nSoup" {
		t.Fatal(detectionUser("Soup"))
	}
	if textUser("Soup") != "Please extract the recipe from this text and return the structured JSON data:\n\nSoup" {
		t.Fatal(textUser("Soup"))
	}
}

func sameText(t *testing.T, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	n := 0
	for n < len(got) && n < len(want) && got[n] == want[n] {
		n++
	}
	lo := n - 40
	if lo < 0 {
		lo = 0
	}
	hi := n + 40
	ghi, whi := hi, hi
	if ghi > len(got) {
		ghi = len(got)
	}
	if whi > len(want) {
		whi = len(want)
	}
	t.Fatalf("mismatch at %d\ngot  %q\nwant %q", n, got[lo:ghi], want[lo:whi])
}
