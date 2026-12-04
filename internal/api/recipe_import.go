package api

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/recipes"
)

const (
	recipeFileMax  = 20 << 20
	recipeTotalMax = 50 << 20
	recipeMaxFiles = 3
	recipeTypes    = ".jpg, .jpeg, .png, .txt"
)

// urlFetchTimeout is the URL import deadline. Tests shorten it.
var urlFetchTimeout = 15 * time.Second

func (a *App) createRecipe(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	parts, err := readForm(r)
	if err != nil && !errors.Is(err, http.ErrNotMultipart) {
		msg := err.Error()
		if msg == "" {
			msg = "Failed to create recipe"
		}
		writeError(w, http.StatusInternalServerError, msg, msg)
		return
	}
	if len(parts) == 0 {
		writeH3Error(w, http.StatusBadRequest, "No file provided")
		return
	}
	detectOnly := false
	selected := ""
	extracted := ""
	var files []recipeFile
	for _, part := range parts {
		if part.filename == "" {
			switch part.name {
			case "detectOnly":
				detectOnly = string(part.data) == "true"
			case "selectedRecipe":
				if selected == "" {
					selected = string(part.data)
				}
			case "extractedText":
				if extracted == "" {
					extracted = string(part.data)
				}
			}
			continue
		}
		if strings.HasPrefix(part.name, "file_") {
			files = append(files, recipeFile{
				name:     part.name,
				filename: part.filename,
				data:     part.data,
				size:     part.size,
				ext:      fileExt(part.filename),
			})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	if extracted != "" && len(files) == 0 {
		a.importText(w, r, extracted, selected, "image")
		return
	}
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "No valid file found in upload", "No valid file found in upload")
		return
	}
	if len(files) > recipeMaxFiles {
		writeError(w, http.StatusBadRequest, "Too many files. Maximum 3 images allowed.", "Too many files. Maximum 3 images allowed.")
		return
	}
	var total int64
	for _, f := range files {
		total += f.size
	}
	if total > recipeTotalMax {
		writeError(w, http.StatusBadRequest, "Total file size too large. Maximum: 50MB", "Total file size too large. Maximum: 50MB")
		return
	}
	var images, texts []recipeFile
	for _, f := range files {
		if f.size > recipeFileMax {
			msg := `File "` + f.filename + `" too large. Maximum: 20MB`
			writeError(w, http.StatusBadRequest, msg, msg)
			return
		}
		switch {
		case isImageExt(f.ext):
			images = append(images, f)
		case f.ext == ".txt":
			texts = append(texts, f)
		default:
			msg := `Invalid file type for "` + f.filename + `". Allowed: ` + recipeTypes
			writeH3Error(w, http.StatusBadRequest, msg)
			return
		}
	}
	if len(images) > 0 && len(texts) > 0 {
		msg := "Cannot mix image and text files. Upload either images OR a text file."
		writeError(w, http.StatusBadRequest, msg, msg)
		return
	}
	caller, ok := a.recipeCaller(w)
	if !ok {
		return
	}
	names, err := tagNames(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
		return
	}
	if detectOnly {
		if len(images) > 0 {
			d, err := caller.DetectImages(r.Context(), toImages(images))
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
				return
			}
			writeDetection(w, d)
			return
		}
		if len(texts) > 0 {
			text := string(texts[0].data)
			d, err := caller.DetectText(r.Context(), text)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
				return
			}
			d.ExtractedText = text
			writeDetection(w, d)
			return
		}
	}
	if len(images) > 0 {
		var parsed recipes.Parsed
		var err error
		imgs := toImages(images)
		if len(imgs) == 1 {
			parsed, err = caller.ParseImage(r.Context(), imgs[0], names)
		} else {
			parsed, err = caller.ParseImages(r.Context(), imgs, names)
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
			return
		}
		a.writeImported(w, db, parsed, "image")
		return
	}
	if len(texts) > 0 {
		parsed, err := caller.ParseText(r.Context(), string(texts[0].data), names, selected)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
			return
		}
		a.writeImported(w, db, parsed, "text")
		return
	}
	msg := "Invalid file type. Allowed: " + recipeTypes
	writeError(w, http.StatusBadRequest, msg, msg)
}

func (a *App) createRecipeFromURL(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.requireDB(w); !ok {
		return
	}
	body, err := readValue(r)
	if err != nil {
		msg := err.Error()
		if msg == "" {
			msg = "Failed to create recipe from URL"
		}
		writeError(w, http.StatusInternalServerError, msg, msg)
		return
	}
	obj, _ := body.(map[string]any)
	rawURL, _ := obj["url"].(string)
	if rawURL == "" {
		writeH3Error(w, http.StatusBadRequest, "URL is required")
		return
	}
	rawURL = recipes.ConvertGitHubURL(rawURL)
	if !recipes.ValidRecipeURL(rawURL) {
		writeError(w, http.StatusBadRequest, "Invalid URL. Must be http or https.", "Invalid URL. Must be http or https.")
		return
	}
	detectOnly, _ := obj["detectOnly"].(bool)
	selected, _ := obj["selectedRecipe"].(string)
	text, status, msg := a.fetchRecipeURL(r.Context(), rawURL)
	if status != 0 {
		writeError(w, status, msg, msg)
		return
	}
	if detectOnly {
		caller, ok := a.recipeCaller(w)
		if !ok {
			return
		}
		d, err := caller.DetectText(r.Context(), text)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
			return
		}
		d.ExtractedText = text
		writeDetection(w, d)
		return
	}
	a.importText(w, r, text, selected, "url")
}

func (a *App) fetchRecipeURL(ctx context.Context, rawURL string) (string, int, string) {
	ctx, cancel := context.WithTimeout(ctx, urlFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", http.StatusInternalServerError, err.Error()
	}
	req.Header.Set("User-Agent", "Glance Recipe Parser/1.0")
	req.Header.Set("Accept", "text/html, text/plain, application/json, */*")
	client := a.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", http.StatusRequestTimeout, "Request timed out. The URL took too long to respond."
		}
		return "", http.StatusBadGateway, "Failed to fetch URL: " + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", resp.StatusCode, "Failed to fetch URL: " + http.StatusText(resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return "", http.StatusBadGateway, "Failed to fetch URL: " + err.Error()
	}
	text := recipes.RecipeText(resp.Header.Get("Content-Type"), string(body))
	if strings.TrimSpace(text) == "" || len(strings.TrimSpace(text)) < 50 {
		msg := "Could not extract recipe content from URL. The page may require JavaScript to load content."
		return "", http.StatusBadRequest, msg
	}
	return text, 0, ""
}

func (a *App) importText(w http.ResponseWriter, r *http.Request, text, selected, source string) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	caller, ok := a.recipeCaller(w)
	if !ok {
		return
	}
	names, err := tagNames(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
		return
	}
	parsed, err := caller.ParseText(r.Context(), text, names, selected)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
		return
	}
	a.writeImported(w, db, parsed, source)
}

func (a *App) writeImported(w http.ResponseWriter, db *sql.DB, parsed recipes.Parsed, source string) {
	rec, err := recipes.CreateImported(db, parsed, source)
	if err != nil {
		fallback := "Failed to create recipe"
		if source == "url" {
			fallback = "Failed to create recipe from URL"
		}
		msg := err.Error()
		if msg == "" {
			msg = fallback
		}
		writeError(w, http.StatusInternalServerError, msg, msg)
		return
	}
	suggested := make([]any, 0, len(parsed.SuggestedTags))
	for _, name := range parsed.SuggestedTags {
		tag, created, err := recipes.CreateTag(db, name)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
			return
		}
		if !created {
			suggested = append(suggested, tag)
			continue
		}
		counted, err := recipes.FindTag(db, tag.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
			return
		}
		suggested = append(suggested, counted)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":       true,
		"recipe":        rec,
		"suggestedTags": suggested,
	})
}

func (a *App) recipeCaller(w http.ResponseWriter) (recipes.Caller, bool) {
	settings, err := a.openAISettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), err.Error())
		return recipes.Caller{}, false
	}
	return recipes.Caller{HTTP: a.openAIClient(), Settings: settings}, true
}

func (a *App) openAISettings() (recipes.Settings, error) {
	key, model := "", ""
	if a.Config != nil {
		cfg := a.Config.Get()
		key, _ = cfg.Get("openai").Get("apiKey").String()
		model, _ = cfg.Get("openai").Get("model").String()
	}
	if key == "" {
		key = os.Getenv("OPENAI_API_KEY")
	}
	return recipes.Resolve(key, model)
}

func (a *App) openAIClient() *http.Client {
	base := a.HTTP
	if base == nil {
		base = http.DefaultClient
	}
	client := *base
	if client.Timeout == 0 || client.Timeout <= 30*time.Second {
		client.Timeout = 2 * time.Minute
	}
	return &client
}

type recipeFile struct {
	name     string
	filename string
	ext      string
	data     []byte
	size     int64
}

func fileExt(name string) string {
	lower := strings.ToLower(name)
	i := strings.LastIndex(lower, ".")
	if i < 0 {
		return lower
	}
	return lower[i:]
}

func isImageExt(ext string) bool {
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}

func toImages(files []recipeFile) []recipes.Image {
	out := make([]recipes.Image, len(files))
	for i, f := range files {
		out[i] = recipes.Image{MIME: imageMIME(f.ext), Base64: base64.StdEncoding.EncodeToString(f.data)}
	}
	return out
}

func imageMIME(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

func tagNames(db *sql.DB) ([]string, error) {
	tags, err := recipes.ListTags(db)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}
	return names, nil
}

func writeDetection(w http.ResponseWriter, d recipes.Detection) {
	list := d.Recipes
	if list == nil {
		list = []recipes.Detected{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"detection": map[string]any{
			"multipleRecipes": d.MultipleRecipes,
			"recipes":         list,
			"extractedText":   d.ExtractedText,
		},
	})
}
