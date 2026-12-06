package api

import (
	"io"
	"net/http"

	"github.com/hglattergotz/glance-go/internal/recipes"
)

// storeRecipeJSON accepts one formed recipe and stores it.
// The body is the ingestion-prompt JSON. This handler does not fetch a URL
// and does not call OpenAI.
func (a *App) storeRecipeJSON(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, recipes.MaxRecipeJSON+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON", "Invalid JSON")
		return
	}
	if len(body) > recipes.MaxRecipeJSON {
		msg := "Recipe JSON must be at most 1MB"
		writeError(w, http.StatusBadRequest, msg, msg)
		return
	}
	parsed, err := recipes.ParseFormed(string(body))
	if err != nil {
		msg := err.Error()
		writeError(w, http.StatusBadRequest, msg, msg)
		return
	}
	rec, err := recipes.StoreFormed(db, parsed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create recipe", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "recipe": rec})
}
