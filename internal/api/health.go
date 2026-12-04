package api

import (
	"net/http"

	"github.com/hglattergotz/glance-go/internal/health"
)

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	health.Write(w, r, a.databaseOK(), a.Env)
}
