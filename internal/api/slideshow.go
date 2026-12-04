package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/hglattergotz/glance-go/internal/photos"
)

func (a *App) listImages(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	images, err := photos.ListNewest(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list slideshow images", "Failed to list slideshow images")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"images": images, "count": len(images)})
}

func (a *App) deleteImages(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete images", "Failed to delete images")
		return
	}
	obj, _ := asMap(body)
	names, _ := obj["filenames"].([]any)
	if len(names) == 0 {
		writeError(w, http.StatusBadRequest, "No filenames provided", "No filenames provided")
		return
	}
	var deleted []string
	var errors []string
	for _, raw := range names {
		filename, ok := raw.(string)
		if !ok || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, `\`) {
			errors = append(errors, filenameString(raw)+": Invalid filename")
			continue
		}
		if strings.HasPrefix(filename, ".") {
			errors = append(errors, filename+": Cannot delete hidden files")
			continue
		}
		filePath := filepath.Join(a.slideshowDir(), filename)
		if !inside(a.slideshowDir(), filePath) || strings.Contains(filePath, ".thumbnails") {
			errors = append(errors, filename+": Invalid file path")
			continue
		}
		err := os.Remove(filePath)
		if err != nil && !os.IsNotExist(err) {
			errors = append(errors, filename+": Failed to delete - "+err.Error())
			continue
		}
		_ = os.Remove(filepath.Join(a.thumbDir(), filename))
		_ = photos.DeleteByFilename(db, filename)
		if os.IsNotExist(err) {
			errors = append(errors, filename+": File not found on disk (database record removed)")
			continue
		}
		deleted = append(deleted, filename)
	}
	if deleted == nil {
		deleted = []string{}
	}
	resp := map[string]any{
		"success": len(deleted) > 0,
		"deleted": deleted,
		"count":   len(deleted),
	}
	if len(errors) > 0 {
		resp["errors"] = errors
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *App) getImage(w http.ResponseWriter, r *http.Request) {
	a.serveSlide(w, r, false)
}

func (a *App) getThumbnail(w http.ResponseWriter, r *http.Request) {
	a.serveSlide(w, r, true)
}

func (a *App) serveSlide(w http.ResponseWriter, r *http.Request, thumbnail bool) {
	name := r.PathValue("path")
	if name == "" {
		writeError(w, http.StatusBadRequest, "No image path provided", "No image path provided")
		return
	}
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		writeError(w, http.StatusBadRequest, "Invalid image path", "Invalid image path")
		return
	}
	original := filepath.Join(a.slideshowDir(), filepath.FromSlash(name))
	thumb := filepath.Join(a.thumbDir(), filepath.FromSlash(name))
	if !inside(a.slideshowDir(), original) || (thumbnail && !inside(a.thumbDir(), thumb)) {
		writeError(w, http.StatusBadRequest, "Invalid image path", "Invalid image path")
		return
	}
	path := original
	if thumbnail {
		if _, err := os.Stat(thumb); err == nil {
			path = thumb
		}
	}
	if _, err := os.Stat(path); err != nil {
		writeError(w, http.StatusNotFound, "Image not found", "Image not found")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, path)
}

func (a *App) photosDisabled(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Photos module not implemented",
		"status":  "disabled",
		"data":    []any{},
	})
}

func (a *App) slideshowDir() string {
	return filepath.Join(a.DataDir, "slideshow")
}

func (a *App) thumbDir() string {
	return filepath.Join(a.slideshowDir(), ".thumbnails")
}

func inside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func filenameString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
