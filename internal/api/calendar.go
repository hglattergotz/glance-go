package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/hglattergotz/glance-go/internal/calendar"
	"github.com/hglattergotz/glance-go/internal/jsonx"
)

func (a *App) getCalendar(w http.ResponseWriter, r *http.Request) {
	_, account, cals, ok := a.calendarAccount(w, r, false)
	if !ok {
		return
	}
	if account.PrivateKey == "" && account.Email == "" {
		writeError(w, http.StatusBadRequest, "Google service account not configured", "Google service account not configured")
		return
	}
	token, err := calendar.AccessToken(r.Context(), a.HTTP, account, a.now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar list", "Failed to fetch calendar list")
		return
	}
	list, err := calendar.ListCalendars(r.Context(), a.HTTP, token, cals)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar list", "Failed to fetch calendar list")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"calendars": list, "total": len(list)})
}

func (a *App) getCalendarEvents(w http.ResponseWriter, r *http.Request) {
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar events", "Failed to fetch calendar events")
		return
	}
	module := cfg.Get("modules").Get("calendar")
	if module == nil || !module.IsObject() {
		writeError(w, http.StatusNotFound, "Calendar module not configured", "Calendar module not configured")
		return
	}
	when := a.now()
	if raw := r.URL.Query().Get("date"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			if parsed, err = time.Parse("2006-01-02", raw); err != nil {
				writeError(w, http.StatusBadRequest, "invalid date", "invalid date")
				return
			}
		}
		when = parsed.In(a.now().Location())
	}
	weeks := 1
	if raw := r.URL.Query().Get("weeks"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			weeks = n
		}
	}
	weekStart, _ := module.Get("weekStartDay").String()
	start, end := calendar.WeekBounds(when, weekStart, weeks)
	account := readAccount(module)
	if account.PrivateKey == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"events":      []any{},
			"configured":  false,
			"message":     "calendar not configured",
			"weekStart":   iso(start),
			"weekEnd":     iso(end),
			"currentTime": iso(when),
		})
		return
	}
	showAllDay := true
	if value, ok := module.Get("showAllDayEvents").Bool(); ok {
		showAllDay = value
	}
	token, err := calendar.AccessToken(r.Context(), a.HTTP, account, a.now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar events", "Failed to fetch calendar events")
		return
	}
	events, err := calendar.FetchEvents(r.Context(), a.HTTP, token, readCalendars(module), start, end, showAllDay)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar events", "Failed to fetch calendar events")
		return
	}
	if events == nil {
		events = []calendar.Event{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events":      events,
		"weekStart":   iso(start),
		"weekEnd":     iso(end),
		"currentTime": iso(when),
	})
}

func (a *App) calendarAccount(w http.ResponseWriter, r *http.Request, allowMissing bool) (*jsonx.Node, calendar.Account, []calendar.Calendar, bool) {
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch calendar list", "Failed to fetch calendar list")
		return nil, calendar.Account{}, nil, false
	}
	module := cfg.Get("modules").Get("calendar")
	if module == nil || !module.IsObject() {
		if allowMissing {
			return cfg, calendar.Account{}, nil, true
		}
		writeError(w, http.StatusBadRequest, "Google service account not configured", "Google service account not configured")
		return nil, calendar.Account{}, nil, false
	}
	account := readAccount(module)
	if account.Email == "" && account.PrivateKey == "" {
		writeError(w, http.StatusBadRequest, "Google service account not configured", "Google service account not configured")
		return nil, calendar.Account{}, nil, false
	}
	return cfg, account, readCalendars(module), true
}

func readAccount(module *jsonx.Node) calendar.Account {
	sa := module.Get("serviceAccount")
	email, _ := sa.Get("client_email").String()
	key, _ := sa.Get("private_key").String()
	subject, _ := module.Get("impersonateUser").String()
	return calendar.Account{Email: email, PrivateKey: key, Subject: subject}
}

func readCalendars(module *jsonx.Node) []calendar.Calendar {
	node := module.Get("calendars")
	if node == nil || !node.IsArray() {
		return nil
	}
	var out []calendar.Calendar
	for _, item := range node.Elems() {
		id, _ := item.Get("id").String()
		if id == "" {
			continue
		}
		name, _ := item.Get("name").String()
		color, _ := item.Get("color").String()
		out = append(out, calendar.Calendar{ID: id, Name: name, Color: color})
	}
	return out
}

func iso(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
