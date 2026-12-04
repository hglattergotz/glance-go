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
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/health"
	"github.com/hglattergotz/glance-go/web"
)

// Run listens on addr until ctx is cancelled. dataDir must be non-empty.
// The database is not opened yet.
func Run(ctx context.Context, addr, dataDir string) error {
	if strings.TrimSpace(addr) == "" {
		return errors.New("addr is required")
	}
	if strings.TrimSpace(dataDir) == "" {
		return errors.New("data dir is required")
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	return Serve(ctx, ln)
}

// Serve accepts on ln until ctx is cancelled, then shuts the server down.
func Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           NewHandler(),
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

// NewHandler serves the placeholder frontend and GET /api/health.
func NewHandler() http.Handler {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		panic(err)
	}
	return &handler{files: sub}
}

type handler struct {
	files fs.FS
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/health" {
		health.ServeHTTP(w, r)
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
