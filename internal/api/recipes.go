package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/hglattergotz/glance-go/internal/recipes"
)

func (a *App) listRecipes(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	filter := recipes.ListFilter{Letter: r.URL.Query().Get("letter")}
	if raw := r.URL.Query().Get("tags"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			id, err := strconv.Atoi(strings.TrimSpace(part))
			if err == nil {
				filter.TagIDs = append(filter.TagIDs, id)
			}
		}
	}
	if n, ok := positiveInt(r.URL.Query().Get("maxTime")); ok {
		filter.MaxTime = &n
	}
	if n, ok := positiveInt(r.URL.Query().Get("minTime")); ok {
		filter.MinTime = &n
	}
	list, err := recipes.List(db, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list recipes", "Failed to list recipes")
		return
	}
	letters, err := recipes.AvailableLetters(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list recipes", "Failed to list recipes")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"recipes":          list,
		"count":            len(list),
		"availableLetters": letters,
	})
}

func (a *App) getRecipe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := recipeID(w, r)
	if !ok {
		return
	}
	recipe, err := recipes.Get(db, id)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Recipe not found", "Recipe not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get recipe", "Failed to get recipe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recipe": recipe})
}

func (a *App) putRecipe(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := recipeID(w, r)
	if !ok {
		return
	}
	if _, err := recipes.Get(db, id); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Recipe not found", "Recipe not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe", err.Error())
		return
	}
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe", "Failed to update recipe")
		return
	}
	obj, _ := asMap(body)
	if obj == nil {
		obj = map[string]any{}
	}
	fields := recipes.UpdateFields{}
	if _, present := obj["title"]; present {
		title, _ := textOf(obj["title"])
		fields.Title = &title
	}
	if raw, present := obj["ingredients"]; present {
		fields.Ingredients = parseIngredients(raw)
	}
	if raw, present := obj["instructions"]; present {
		fields.Instructions = parseStringList(raw, true)
	}
	if _, present := obj["prepTimeMinutes"]; present {
		fields.Prep = coerceTime(obj["prepTimeMinutes"])
		fields.PrepSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["cookTimeMinutes"]; present {
		fields.Cook = coerceTime(obj["cookTimeMinutes"])
		fields.CookSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["totalTimeMinutes"]; present {
		fields.Total = coerceTime(obj["totalTimeMinutes"])
		fields.TotalSet = true
		fields.AnyTiming = true
	}
	if _, present := obj["timingNotes"]; present {
		fields.TimingNotes = emptyAsNil(obj["timingNotes"])
		fields.TimingSet = true
	}
	if _, present := obj["servings"]; present {
		fields.Servings = emptyAsNil(obj["servings"])
		fields.ServingsSet = true
	}
	if raw, present := obj["equipment"]; present {
		list := []string{}
		if _, isArray := raw.([]any); isArray {
			list = *parseStringList(raw, false)
		}
		fields.Equipment = &list
	}
	if raw, present := obj["notes"]; present {
		list := []string{}
		if _, isArray := raw.([]any); isArray {
			list = *parseStringList(raw, false)
		}
		fields.Notes = &list
	}
	if err := recipes.Update(db, id, fields); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe", err.Error())
		return
	}
	recipe, err := recipes.Get(db, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe", "Failed to update recipe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "recipe": recipe})
}

func (a *App) deleteRecipe(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := recipeID(w, r)
	if !ok {
		return
	}
	if _, err := recipes.Get(db, id); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Recipe not found", "Recipe not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete recipe", "Failed to delete recipe")
		return
	}
	if err := recipes.Delete(db, id); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete recipe", "Failed to delete recipe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Recipe deleted successfully"})
}

func (a *App) putRecipeTags(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := recipeID(w, r)
	if !ok {
		return
	}
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe tags", "Failed to update recipe tags")
		return
	}
	obj, _ := asMap(body)
	raw, isArray := obj["tagIds"].([]any)
	if obj == nil || !isArray {
		writeError(w, http.StatusBadRequest, "tagIds must be an array of numbers", "tagIds must be an array of numbers")
		return
	}
	if _, err := recipes.Get(db, id); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Recipe not found", "Recipe not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe tags", "Failed to update recipe tags")
		return
	}
	var ids []int
	for _, item := range raw {
		if n, ok := numberOf(item); ok {
			ids = append(ids, int(n))
		}
	}
	if ids == nil {
		ids = []int{}
	}
	if err := recipes.SetTags(db, id, ids); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe tags", "Failed to update recipe tags")
		return
	}
	recipe, err := recipes.Get(db, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update recipe tags", "Failed to update recipe tags")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "recipe": recipe})
}

func (a *App) listTags(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	tags, err := recipes.ListTags(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list tags", "Failed to list tags")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags, "count": len(tags)})
}

func (a *App) createTag(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	name, ok := tagName(w, r)
	if !ok {
		return
	}
	tag, created, err := recipes.CreateTag(db, name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create tag", "Failed to create tag")
		return
	}
	var payload any = tag
	if created {
		counted, err := recipes.FindTag(db, tag.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to create tag", "Failed to create tag")
			return
		}
		payload = counted
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "tag": payload, "created": created})
}

func (a *App) renameTag(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := tagID(w, r)
	if !ok {
		return
	}
	name, ok := tagName(w, r)
	if !ok {
		return
	}
	if _, err := recipes.FindTag(db, id); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Tag not found", "Tag not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update tag", "Failed to update tag")
		return
	}
	existing, err := recipes.FindTagByName(db, name)
	if err != nil && err != sql.ErrNoRows {
		writeError(w, http.StatusInternalServerError, "Failed to update tag", "Failed to update tag")
		return
	}
	if err == nil && existing.ID != id {
		writeError(w, http.StatusConflict, "A tag with this name already exists", "A tag with this name already exists")
		return
	}
	if _, err := recipes.RenameTag(db, id, strings.ToLower(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update tag", "Failed to update tag")
		return
	}
	tag, err := recipes.FindTag(db, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update tag", "Failed to update tag")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "tag": tag})
}

func (a *App) deleteTag(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	id, ok := tagID(w, r)
	if !ok {
		return
	}
	tag, err := recipes.FindTag(db, id)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Tag not found", "Tag not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete tag", "Failed to delete tag")
		return
	}
	count, err := recipes.TagInUse(db, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete tag", "Failed to delete tag")
		return
	}
	if count > 0 && r.URL.Query().Get("force") != "true" {
		writeJSON(w, http.StatusOK, map[string]any{
			"success":     false,
			"warning":     true,
			"message":     "Tag \"" + tag.Name + "\" is assigned to " + strconv.Itoa(count) + " recipe(s). Use force=true to delete anyway.",
			"recipeCount": count,
		})
		return
	}
	if err := recipes.DeleteTag(db, id); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete tag", "Failed to delete tag")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":            true,
		"message":            "Tag deleted successfully",
		"removedFromRecipes": count,
	})
}

func recipeID(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.PathValue("id")
	if raw == "" {
		raw, _ = r.Context().Value(pathIDKey{}).(string)
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid recipe ID", "Invalid recipe ID")
		return 0, false
	}
	return id, true
}

func tagID(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.PathValue("id")
	if raw == "" {
		raw, _ = r.Context().Value(pathIDKey{}).(string)
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid tag ID", "Invalid tag ID")
		return 0, false
	}
	return id, true
}

func tagName(w http.ResponseWriter, r *http.Request) (string, bool) {
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Tag name is required", "Tag name is required")
		return "", false
	}
	obj, _ := asMap(body)
	name, _ := textOf(obj["name"])
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Tag name is required", "Tag name is required")
		return "", false
	}
	if len(name) < 2 {
		writeH3Error(w, http.StatusBadRequest, "Tag name must be at least 2 characters")
		return "", false
	}
	if len(name) > 50 {
		writeError(w, http.StatusBadRequest, "Tag name must be less than 50 characters", "Tag name must be less than 50 characters")
		return "", false
	}
	return name, true
}

func positiveInt(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func parseIngredients(raw any) *[]recipes.Ingredient {
	items, ok := raw.([]any)
	out := []recipes.Ingredient{}
	if !ok {
		return &out
	}
	for _, item := range items {
		obj, _ := item.(map[string]any)
		out = append(out, recipes.NewIngredient(asLooseString(obj["amount"]), asLooseString(obj["unit"]), asLooseString(obj["item"])))
	}
	return &out
}

func parseStringList(raw any, nilOnBad bool) *[]string {
	items, ok := raw.([]any)
	out := []string{}
	if !ok {
		if nilOnBad {
			return &out
		}
		return &out
	}
	for _, item := range items {
		out = append(out, asLooseString(item))
	}
	return &out
}

func asLooseString(v any) string {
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

func coerceTime(v any) *int {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok && s == "" {
		return nil
	}
	text := asLooseString(v)
	if text == "" {
		if n, ok := numberOf(v); ok {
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

func emptyAsNil(v any) *string {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	return &s
}
