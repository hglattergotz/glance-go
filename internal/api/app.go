// Package api is the HTTP API: config, SQLite, weather, calendar, recipes, and slideshow.
package api

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hglattergotz/glance-go/internal/appdb"
	"github.com/hglattergotz/glance-go/internal/configstore"
)

// App is one data directory's server state.
type App struct {
	DB      *sql.DB
	DBErr   error
	DBPath  string
	DataDir string
	Config  *configstore.Store
	HTTP    *http.Client
	Env     string
	Now     func() time.Time
	mux     *http.ServeMux

	jobsOnce    sync.Once
	jobsStarted atomic.Int32
}

// Open prepares the database and config for dataDir.
// A database that cannot be opened is reported by /api/health; the caller can still serve.
func Open(dataDir string) (*App, error) {
	if strings.TrimSpace(dataDir) == "" {
		return nil, errDataDir
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	dbPath := appdb.DBPath(dataDir, os.Getenv("DATABASE_PATH"))
	db, dbErr := appdb.Open(dbPath)
	example := ""
	if wd, err := os.Getwd(); err == nil {
		candidate := filepath.Join(wd, "config.example.json")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			example = candidate
		}
	}
	env := "production"
	switch os.Getenv("GLANCE_ENV") {
	case "development", "dev":
		env = "development"
	}
	app := &App{
		DB:      db,
		DBErr:   dbErr,
		DBPath:  dbPath,
		DataDir: dataDir,
		Config:  configstore.Open(filepath.Join(dataDir, "config.json"), example),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
		Env:     env,
		Now:     time.Now,
	}
	app.routes()
	return app, nil
}

var errDataDir = errString("data dir is required")

type errString string

func (e errString) Error() string { return string(e) }

// Close closes the database.
func (a *App) Close() error {
	if a == nil || a.DB == nil {
		return nil
	}
	return a.DB.Close()
}

func (a *App) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *App) databaseOK() bool {
	if a == nil || a.DB == nil || a.DBErr != nil {
		return false
	}
	return appdb.Ping(a.DB) == nil
}

// ServeHTTP dispatches /api routes.
// Path wildcards are filled in only when ServeMux serves the request itself.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if a == nil || a.mux == nil {
		writeError(w, http.StatusServiceUnavailable, "server is not ready", "server is not ready")
		return
	}
	if _, pattern := a.mux.Handler(r); pattern == "" {
		path := r.URL.Path
		writeJSON(w, http.StatusNotFound, map[string]any{
			"statusCode":    http.StatusNotFound,
			"statusMessage": "API endpoint not found: " + path,
			"message":       "API endpoint not found: " + path,
			"data": map[string]any{
				"path":    path,
				"message": "This endpoint is not implemented in the Glance application",
			},
		})
		return
	}
	a.mux.ServeHTTP(w, r)
}

func (a *App) routes() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/config", a.getConfig)
	mux.HandleFunc("POST /api/config", a.postConfig)
	mux.HandleFunc("GET /api/config/{module}", a.getModule)
	mux.HandleFunc("POST /api/config/{module}", a.postModule)
	mux.HandleFunc("GET /api/weather", a.getWeather)
	mux.HandleFunc("POST /api/weather/location", a.postWeatherLocation)
	mux.HandleFunc("POST /api/weather/geocode", a.postWeatherGeocode)
	mux.HandleFunc("GET /api/calendar", a.getCalendar)
	mux.HandleFunc("GET /api/calendar/events", a.getCalendarEvents)
	mux.HandleFunc("/api/recipe", a.dispatchRecipe)
	mux.HandleFunc("/api/recipe/{rest...}", a.dispatchRecipe)
	mux.HandleFunc("GET /api/slideshow/images", a.listImages)
	mux.HandleFunc("POST /api/slideshow/delete", a.deleteImages)
	mux.HandleFunc("POST /api/slideshow/upload", a.uploadSlideshow)
	mux.HandleFunc("GET /api/slideshow/image/{path...}", a.getImage)
	mux.HandleFunc("GET /api/slideshow/thumbnail/{path...}", a.getThumbnail)
	mux.HandleFunc("GET /api/photos/refresh-stream", a.photosDisabled)
	a.mux = mux
}

func (a *App) dispatchRecipe(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(r.PathValue("rest"), "/")
	var parts []string
	if rest != "" {
		parts = strings.Split(rest, "/")
	}
	with := func(id string) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), pathIDKey{}, id))
	}
	switch {
	case r.Method == http.MethodGet && len(parts) == 0:
		a.listRecipes(w, r)
	case r.Method == http.MethodGet && rest == "tags":
		a.listTags(w, r)
	case r.Method == http.MethodPost && rest == "tags/create":
		a.createTag(w, r)
	case r.Method == http.MethodPut && len(parts) == 2 && parts[0] == "tags":
		a.renameTag(w, with(parts[1]))
	case r.Method == http.MethodDelete && len(parts) == 2 && parts[0] == "tags":
		a.deleteTag(w, with(parts[1]))
	case r.Method == http.MethodPost && rest == "create":
		a.createRecipe(w, r)
	case r.Method == http.MethodPost && rest == "create-from-url":
		a.createRecipeFromURL(w, r)
	case r.Method == http.MethodPost && rest == "json":
		a.storeRecipeJSON(w, r)
	case r.Method == http.MethodGet && len(parts) == 1:
		a.getRecipe(w, with(parts[0]))
	case r.Method == http.MethodPut && len(parts) == 1:
		a.putRecipe(w, with(parts[0]))
	case r.Method == http.MethodDelete && len(parts) == 1:
		a.deleteRecipe(w, with(parts[0]))
	case r.Method == http.MethodPut && len(parts) == 2 && parts[1] == "tags":
		a.putRecipeTags(w, with(parts[0]))
	default:
		if r.Method != http.MethodGet && r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodDelete {
			w.Header().Set("Allow", "GET, POST, PUT, DELETE")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed", "method not allowed")
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]any{
			"statusCode":    http.StatusNotFound,
			"statusMessage": "API endpoint not found: " + r.URL.Path,
			"message":       "API endpoint not found: " + r.URL.Path,
		})
	}
}

type pathIDKey struct{}

func (a *App) requireDB(w http.ResponseWriter) (*sql.DB, bool) {
	if a.DB == nil || a.DBErr != nil {
		writeError(w, http.StatusInternalServerError, "database is not open", "database is not open")
		return nil, false
	}
	return a.DB, true
}
