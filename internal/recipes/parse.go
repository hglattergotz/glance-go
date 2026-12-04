package recipes

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Parsed is a recipe extracted from an OpenAI response, before it is stored.
type Parsed struct {
	Title            string
	Ingredients      []Ingredient
	Instructions     []string
	SuggestedTags    []string
	DetectedLanguage *string
	PrepTimeMinutes  *int
	CookTimeMinutes  *int
	TotalTimeMinutes *int
	TimingSource     string
	TimingNotes      *string
	Servings         *string
	Equipment        []string
	Notes            []string
}

// ParseOpenAIResponse validates and normalizes a model reply.
// An explicit or calculated timing source is kept as given and does not
// invent a total. Otherwise prep and cook with no total become a calculated total.
func ParseOpenAIResponse(content string) (Parsed, error) {
	jsonContent := stripFence(content)

	var parsed map[string]any
	if err := json.Unmarshal([]byte(jsonContent), &parsed); err != nil {
		return Parsed{}, fmt.Errorf("Failed to parse recipe data: %s", err.Error())
	}
	title, _ := parsed["title"].(string)
	if strings.TrimSpace(title) == "" {
		return Parsed{}, fmt.Errorf("Failed to parse recipe data: Invalid or missing title")
	}
	rawIngredients, ok := parsed["ingredients"].([]any)
	if !ok {
		return Parsed{}, fmt.Errorf("Failed to parse recipe data: Invalid or missing ingredients array")
	}
	rawSteps, ok := parsed["instructions"].([]any)
	if !ok {
		return Parsed{}, fmt.Errorf("Failed to parse recipe data: Invalid or missing instructions array")
	}
	rawTags, _ := parsed["suggestedTags"].([]any)
	ingredients := make([]Ingredient, 0, len(rawIngredients))
	for _, raw := range rawIngredients {
		obj, _ := raw.(map[string]any)
		item := strings.TrimSpace(asText(obj["item"]))
		if item == "" {
			continue
		}
		ingredients = append(ingredients, NewIngredient(strings.TrimSpace(asText(obj["amount"])), strings.TrimSpace(asText(obj["unit"])), item))
	}
	steps := make([]string, 0, len(rawSteps))
	for _, raw := range rawSteps {
		step := strings.TrimSpace(asText(raw))
		if step != "" {
			steps = append(steps, step)
		}
	}
	tags := make([]string, 0, len(rawTags))
	for _, raw := range rawTags {
		tag := strings.ToLower(strings.TrimSpace(asText(raw)))
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	prep, cook, total, source, notes := normalizeTiming(parsed["timing"])
	var language *string
	if s, ok := parsed["detectedLanguage"].(string); ok && strings.TrimSpace(s) != "" {
		trimmed := strings.TrimSpace(s)
		language = &trimmed
	}
	var servings *string
	if s, ok := parsed["servings"].(string); ok && strings.TrimSpace(s) != "" {
		trimmed := strings.TrimSpace(s)
		servings = &trimmed
	}
	return Parsed{
		Title: strings.TrimSpace(title), Ingredients: ingredients, Instructions: steps,
		SuggestedTags: tags, DetectedLanguage: language,
		PrepTimeMinutes: prep, CookTimeMinutes: cook, TotalTimeMinutes: total,
		TimingSource: source, TimingNotes: notes, Servings: servings,
		Equipment: stringList(parsed["equipment"]), Notes: stringList(parsed["notes"]),
	}, nil
}

func stripFence(content string) string {
	jsonContent := strings.TrimSpace(content)
	if strings.HasPrefix(jsonContent, "```json") {
		jsonContent = jsonContent[len("```json"):]
	} else if strings.HasPrefix(jsonContent, "```") {
		jsonContent = jsonContent[3:]
	}
	if strings.HasSuffix(jsonContent, "```") {
		jsonContent = jsonContent[:len(jsonContent)-3]
	}
	return strings.TrimSpace(jsonContent)
}

func normalizeTiming(raw any) (prep, cook, total *int, source string, notes *string) {
	source = "unavailable"
	obj, ok := raw.(map[string]any)
	if !ok || obj == nil {
		return nil, nil, nil, source, nil
	}
	prep = parseTimeValue(obj["prepTimeMinutes"])
	cook = parseTimeValue(obj["cookTimeMinutes"])
	total = parseTimeValue(obj["totalTimeMinutes"])
	if s, ok := obj["timingSource"].(string); ok && (s == "explicit" || s == "calculated") {
		source = s
	} else if total != nil || prep != nil || cook != nil {
		if prep != nil && cook != nil && total == nil {
			sum := *prep + *cook
			total = &sum
			source = "calculated"
		} else {
			source = "explicit"
		}
	}
	if s, ok := obj["timingNotes"].(string); ok && strings.TrimSpace(s) != "" {
		trimmed := strings.TrimSpace(s)
		notes = &trimmed
	}
	return prep, cook, total, source, notes
}

func parseTimeValue(value any) *int {
	if value == nil {
		return nil
	}
	text := strings.TrimLeftFunc(asText(value), unicode.IsSpace)
	if text == "" {
		return nil
	}
	i := 0
	if text[0] == '+' || text[0] == '-' {
		i = 1
	}
	j := i
	for j < len(text) && text[j] >= '0' && text[j] <= '9' {
		j++
	}
	if j == i {
		return nil
	}
	n, err := strconv.Atoi(text[:j])
	if err != nil || n < 0 {
		return nil
	}
	return &n
}

func asText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(t)
	}
}

func stringList(v any) []string {
	raw, ok := v.([]any)
	if !ok {
		return []string{}
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		s := strings.TrimSpace(asText(item))
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
