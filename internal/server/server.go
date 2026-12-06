// Package server is the HTTP server embedded in the glance binary.
package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/api"
	"github.com/hglattergotz/glance-go/internal/lockfile"
	"github.com/hglattergotz/glance-go/internal/recipes"
	"github.com/hglattergotz/glance-go/web"
)

// Run listens on addr until ctx is cancelled. dataDir must be non-empty.
// The database is opened, the nightly backup and geocode retry jobs start,
// and an exclusive lock is held so restore can see that a server is running.
func Run(ctx context.Context, addr, dataDir string) error {
	if strings.TrimSpace(addr) == "" {
		return errors.New("addr is required")
	}
	if strings.TrimSpace(dataDir) == "" {
		return errors.New("data dir is required")
	}
	app, err := api.Open(dataDir)
	if err != nil {
		return err
	}
	defer app.Close()
	// Write config.json before listen when the data dir has none, and fill
	// modules that an existing file left out. A file that is not JSON stays put
	// so a bad config does not stop the process from answering health checks.
	_, _ = app.Config.Load()
	lock, err := lockfile.Acquire(filepath.Join(dataDir, "glance.lock"))
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	defer lock.Close()
	jobCtx, cancelJobs := context.WithCancel(ctx)
	defer cancelJobs()
	app.StartJobs(jobCtx)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	return Serve(ctx, ln, app)
}

// Serve accepts on ln until ctx is cancelled, then shuts the server down.
func Serve(ctx context.Context, ln net.Listener, app *api.App) error {
	srv := &http.Server{
		Handler:           NewHandler(app),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errc <- err
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return nil
	case err := <-errc:
		return err
	}
}

// NewHandler serves the embedded Vue screens and the API.
func NewHandler(app *api.App) http.Handler {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		panic(err)
	}
	env := "production"
	if app != nil && app.Env != "" {
		env = app.Env
	}
	return &handler{files: sub, app: app, env: env}
}

type handler struct {
	files fs.FS
	app   *api.App
	env   string
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Glance-Environment", h.env)
	if r.URL.Path == "/llms.txt" {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body := []byte(recipes.AgentText())
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "llms.txt", time.Time{}, bytes.NewReader(body))
		return
	}
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		if h.app == nil {
			http.Error(w, "server is not ready", http.StatusServiceUnavailable)
			return
		}
		h.app.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name, ok := resolve(h.files, r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(h.files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if strings.HasSuffix(name, ".html") {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(data))
}

func resolve(files fs.FS, urlPath string) (string, bool) {
	if urlPath == "" {
		urlPath = "/"
	}
	clean := path.Clean("/" + urlPath)
	if clean == "/" {
		return "index.html", true
	}
	rel := strings.TrimPrefix(clean, "/")
	if fileExists(files, rel) {
		return rel, true
	}
	if clean == "/manage" || strings.HasPrefix(clean, "/manage/") {
		return "manage/index.html", true
	}
	return "", false
}

func fileExists(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && !info.IsDir()
}
