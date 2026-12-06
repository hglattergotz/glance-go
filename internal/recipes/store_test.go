package recipes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestStoreFormedLinksTags(t *testing.T) {
	db := openDB(t)
	if _, _, err := CreateTag(db, "Breakfast"); err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseFormed(`{
		"title": " Pancakes ",
		"ingredients": [{"item": "flour", "amount": "1", "unit": "cup"}],
		"instructions": ["Whisk"],
		"suggestedTags": ["Breakfast", "breakfast", " brunch "],
		"servings": "4 servings",
		"equipment": ["whisk"],
		"notes": ["Serve warm"],
		"url": "http://127.0.0.1:1/nope",
		"timing": {"prepTimeMinutes": 10, "cookTimeMinutes": 5, "totalTimeMinutes": 15, "timingSource": "explicit"}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := StoreFormed(db, parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Pancakes" || got.SourceType != "text" || got.Servings == nil || *got.Servings != "4 servings" {
		t.Fatalf("%+v", got)
	}
	if len(got.Ingredients) != 1 || got.Ingredients[0].item != "flour" || len(got.Instructions) != 1 {
		t.Fatalf("%+v", got)
	}
	if len(got.Equipment) != 1 || got.Equipment[0] != "whisk" || len(got.Notes) != 1 {
		t.Fatalf("equipment %v notes %v", got.Equipment, got.Notes)
	}
	if len(got.Tags) != 2 {
		t.Fatalf("tags %+v", got.Tags)
	}
	if got.Tags[0].Name != "breakfast" || got.Tags[1].Name != "brunch" {
		t.Fatalf("tags %+v", got.Tags)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = 'breakfast'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("breakfast rows %d %v", n, err)
	}
}

func TestParseFormedRejectsMissingFields(t *testing.T) {
	cases := []struct {
		body string
		want string
	}{
		{"", "Recipe JSON is required"},
		{"[]", "Recipe must be a JSON object"},
		{"{", "Invalid JSON"},
		{`{"url":"http://example.com/r"}`, "title"},
		{`{"title":"Soup","instructions":["Boil"]}`, "ingredients"},
		{`{"title":"Soup","ingredients":[]}`, "instructions"},
		{`{"title":"Soup","ingredients":[],"instructions":[],"suggestedTags":"soup"}`, "suggestedTags"},
	}
	for _, tc := range cases {
		_, err := ParseFormed(tc.body)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.body, err)
		}
	}
}

func TestSearchTitleAndBody(t *testing.T) {
	db := openDB(t)
	tag, _, err := CreateTag(db, "salt, pepper")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "Tomato Soup", "text", []Ingredient{NewIngredient("2", "cups", "stock")}, []string{"Simmer the stock"}, nil, []string{"plus cooling"}, []int{tag.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "Bread", "text", nil, []string{"Bake until the crumb is set"}, []string{"loaf pan"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "Plain Water", "text", nil, []string{"Pour"}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	notes := "best warm"
	if _, err := db.Exec(`UPDATE recipes SET servings = ?, timing_notes = ? WHERE title = 'Plain Water'`, "1 glass", notes); err != nil {
		t.Fatal(err)
	}

	all, err := Search(db, "  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[0].Title != "Bread" || all[1].Title != "Plain Water" || all[2].Title != "Tomato Soup" {
		t.Fatalf("order %+v", titles(all))
	}
	soup, err := Search(db, "TOMATO")
	if err != nil || len(soup) != 1 || soup[0].Title != "Tomato Soup" || len(soup[0].Tags) != 1 || soup[0].Tags[0].Name != "salt, pepper" {
		t.Fatalf("title %+v %v", soup, err)
	}
	stock, err := Search(db, "stock")
	if err != nil || len(stock) != 1 || stock[0].Title != "Tomato Soup" {
		t.Fatalf("ingredient %+v %v", stock, err)
	}
	crumb, err := Search(db, "CRUMB")
	if err != nil || len(crumb) != 1 || crumb[0].Title != "Bread" {
		t.Fatalf("step %+v %v", crumb, err)
	}
	pan, err := Search(db, "loaf pan")
	if err != nil || len(pan) != 1 || pan[0].Title != "Bread" {
		t.Fatalf("equipment %+v %v", pan, err)
	}
	cool, err := Search(db, "cooling")
	if err != nil || len(cool) != 1 || cool[0].Title != "Tomato Soup" {
		t.Fatalf("notes %+v %v", cool, err)
	}
	glass, err := Search(db, "GLASS")
	if err != nil || len(glass) != 1 || glass[0].Title != "Plain Water" {
		t.Fatalf("servings %+v %v", glass, err)
	}
	warm, err := Search(db, "best warm")
	if err != nil || len(warm) != 1 || warm[0].Title != "Plain Water" {
		t.Fatalf("timing notes %+v %v", warm, err)
	}
	tagged, err := Search(db, "salt, pepper")
	if err != nil || len(tagged) != 0 {
		t.Fatalf("tag name should not match body: %+v %v", tagged, err)
	}
}

func TestApplyPartialRejectsBadTagsBeforeWrite(t *testing.T) {
	db := openDB(t)
	keep, _, err := CreateTag(db, "keep")
	if err != nil {
		t.Fatal(err)
	}
	id, err := Insert(db, "Soup", "text", []Ingredient{NewIngredient("1", "cup", "stock")}, []string{"Simmer"}, nil, nil, []int{keep.ID})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ApplyPartial(db, id, map[string]any{"title": "Changed", "tagIds": "nope"})
	if err == nil || err.Error() != "tagIds must be an array of numbers" {
		t.Fatal(err)
	}
	got, err := Get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Soup" || len(got.Tags) != 1 || got.Tags[0].ID != keep.ID {
		t.Fatalf("changed on rejected body %+v", got)
	}
	next, _, err := CreateTag(db, "next")
	if err != nil {
		t.Fatal(err)
	}
	updated, err := ApplyPartial(db, id, map[string]any{
		"title":           "Changed",
		"prepTimeMinutes": json.Number("0"),
		"cookTimeMinutes": "45 min",
		"equipment":       "nope",
		"tagIds":          []any{json.Number(strconv.Itoa(next.ID)), "skip"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Changed" || updated.PrepTimeMinutes != nil || updated.CookTimeMinutes == nil || *updated.CookTimeMinutes != 45 {
		t.Fatalf("times %+v cook %v", updated, updated.CookTimeMinutes)
	}
	if updated.TimingSource == nil || *updated.TimingSource != "manual" || len(updated.Equipment) != 0 {
		t.Fatalf("source %v equipment %v", updated.TimingSource, updated.Equipment)
	}
	if len(updated.Ingredients) != 1 || updated.Ingredients[0].item != "stock" {
		t.Fatalf("ingredients replaced %+v", updated.Ingredients)
	}
	if len(updated.Tags) != 1 || updated.Tags[0].ID != next.ID {
		t.Fatalf("tags %+v", updated.Tags)
	}
	if _, err := ApplyPartial(db, id, map[string]any{"title": "After Failure", "tagIds": []any{json.Number("99999")}}); err == nil {
		t.Fatal("expected foreign key failure")
	}
	after, err := Get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	if after.Title != "After Failure" || len(after.Tags) != 1 || after.Tags[0].ID != next.ID {
		t.Fatalf("tag replace did not roll back %+v", after)
	}
	if _, err := ApplyPartial(db, 99999, map[string]any{"title": "Missing"}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}

func titles(list []Recipe) []string {
	out := make([]string, len(list))
	for i, rec := range list {
		out[i] = rec.Title
	}
	return out
}
