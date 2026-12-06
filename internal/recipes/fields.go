package recipes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// FieldsFromMap reads the partial object accepted by PUT /api/recipe/:id.
// Present keys are applied. Absent keys are left alone.
func FieldsFromMap(obj map[string]any) UpdateFields {
	if obj == nil {
		obj = map[string]any{}
	}
	var fields UpdateFields
	if _, present := obj["title"]; present {
		title, _ := obj["title"].(string)
		fields.Title = &title
	}
	if raw, present := obj["ingredients"]; present {
		fields.Ingredients = fieldIngredients(raw)
	}
	if raw, present := obj["instructions"]; present {
		list := fieldStrings(raw)
		fields.Instructions = &list
	}
	if _, present := obj["prepTimeMinutes"]; present {
		fields.Prep = fieldTime(obj["prepTimeMinutes"])
		fields.PrepSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["cookTimeMinutes"]; present {
		fields.Cook = fieldTime(obj["cookTimeMinutes"])
		fields.CookSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["totalTimeMinutes"]; present {
		fields.Total = fieldTime(obj["totalTimeMinutes"])
		fields.TotalSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["timingNotes"]; present {
		fields.TimingNotes = fieldTextPtr(obj["timingNotes"])
		fields.TimingSet = true
	}
	if _, present := obj["servings"]; present {
		fields.Servings = fieldTextPtr(obj["servings"])
		fields.ServingsSet = true
	}
	if raw, present := obj["equipment"]; present {
		list := []string{}
		if _, isArray := raw.([]any); isArray {
			list = fieldStrings(raw)
		}
		fields.Equipment = &list
	}
	if raw, present := obj["notes"]; present {
		list := []string{}
		if _, isArray := raw.([]any); isArray {
			list = fieldStrings(raw)
		}
		fields.Notes = &list
	}
	return fields
}

// TagIDsFrom reads the tagIds array from PUT /api/recipe/:id/tags.
// A non-array is rejected. Elements that are not numbers are skipped.
func TagIDsFrom(raw any) ([]int, error) {
	items, ok := raw.([]any)
	if !ok {
		return nil, errors.New("tagIds must be an array of numbers")
	}
	ids := []int{}
	for _, item := range items {
		if n, ok := fieldNumber(item); ok {
			ids = append(ids, int(n))
		}
	}
	return ids, nil
}

// ApplyPartial applies PUT /api/recipe/:id fields, then replaces tags when tagIds is present.
// A tagIds value that is not an array, or a missing recipe, is rejected before either write.
// The tag replace itself is one transaction. A failed insert leaves the previous tags in place.
// When the field write has already succeeded, that field write stays.
func ApplyPartial(db *sql.DB, id int, obj map[string]any) (Recipe, error) {
	if obj == nil {
		obj = map[string]any{}
	}
	if _, err := Get(db, id); err != nil {
		return Recipe{}, err
	}
	replace := false
	var ids []int
	if raw, ok := obj["tagIds"]; ok {
		var err error
		ids, err = TagIDsFrom(raw)
		if err != nil {
			return Recipe{}, err
		}
		replace = true
	}
	if err := Update(db, id, FieldsFromMap(obj)); err != nil {
		return Recipe{}, err
	}
	if replace {
		if err := SetTags(db, id, ids); err != nil {
			return Recipe{}, err
		}
	}
	return Get(db, id)
}

func fieldIngredients(raw any) *[]Ingredient {
	items, ok := raw.([]any)
	out := []Ingredient{}
	if !ok {
		return &out
	}
	for _, item := range items {
		obj, _ := item.(map[string]any)
		out = append(out, NewIngredient(fieldLoose(obj["amount"]), fieldLoose(obj["unit"]), fieldLoose(obj["item"])))
	}
	return &out
}

func fieldStrings(raw any) []string {
	items, ok := raw.([]any)
	out := []string{}
	if !ok {
		return out
	}
	for _, item := range items {
		out = append(out, fieldLoose(item))
	}
	return out
}

func fieldLoose(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

func fieldTime(v any) *int {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok && s == "" {
		return nil
	}
	text := fieldLoose(v)
	if text == "" {
		if n, ok := fieldNumber(v); ok {
			text = strconv.FormatFloat(n, 'f', -1, 64)
		}
	}
	text = strings.TrimSpace(text)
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
	if err != nil || n == 0 {
		return nil
	}
	return &n
}

func fieldTextPtr(v any) *string {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	return &s
}

func fieldNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	default:
		return 0, false
	}
}
