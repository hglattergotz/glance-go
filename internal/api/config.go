package api

import (
	"net/http"

	"github.com/hglattergotz/glance-go/internal/jsonx"
)

func (a *App) getConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load configuration", "Failed to load configuration")
		return
	}
	writeNode(w, http.StatusOK, cfg)
}

func (a *App) postConfig(w http.ResponseWriter, r *http.Request) {
	body, err := readNode(r)
	if err != nil || body == nil || !body.IsObject() {
		writeError(w, http.StatusInternalServerError, "Failed to save configuration", "Failed to save configuration")
		return
	}
	err = a.Config.Update(func(current *jsonx.Node) (*jsonx.Node, error) {
		return jsonx.Merge(current, body), nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save configuration", "Failed to save configuration")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Configuration updated successfully",
	})
}

func (a *App) getModule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("module")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Module ID is required", "Module ID is required")
		return
	}
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load module configuration", "Failed to load module configuration")
		return
	}
	module := cfg.Get("modules").Get(id)
	if module == nil {
		module = jsonx.Object()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"module": id,
		"config": module.AsAny(),
	})
}

func (a *App) postModule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("module")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Module ID is required", "Module ID is required")
		return
	}
	body, err := readNode(r)
	if err != nil || body == nil || !body.IsObject() {
		writeError(w, http.StatusInternalServerError, "Failed to update module configuration", "Failed to update module configuration")
		return
	}
	err = a.Config.Update(func(current *jsonx.Node) (*jsonx.Node, error) {
		if current == nil || !current.IsObject() {
			current = jsonx.Object()
		}
		modules := current.Child("modules")
		existing := modules.Get(id)
		if existing == nil || !existing.IsObject() {
			existing = jsonx.Object()
		}
		modules.Set(id, jsonx.ShallowMerge(existing, body))
		return current, nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update module configuration", "Failed to update module configuration")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Module " + id + " configuration updated successfully",
	})
}
