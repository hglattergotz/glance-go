// Package calendar calls the Google Calendar API with a service-account JWT.
// The access token is cached by a hash of the private key and the subject,
// so a credential change is used on the next request.
// When the calendar module has no private key, callers get an empty event
// list and an explicit not-configured state. There are no sample events.
package calendar

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	tokenAudience = "https://oauth2.googleapis.com/token"
	scopeList     = "https://www.googleapis.com/auth/calendar.calendarlist.readonly https://www.googleapis.com/auth/calendar.calendars.readonly https://www.googleapis.com/auth/calendar.events.readonly"
)

// TokenURL and APIBase are overridable in tests.
var (
	TokenURL = tokenAudience
	APIBase  = "https://www.googleapis.com/calendar/v3"
)

// Account is the service-account fields the JWT needs.
type Account struct {
	Email      string
	PrivateKey string
	Subject    string
}

// NormalizeKey turns the literal \n sequences stored in config.json into newlines.
func NormalizeKey(privateKey string) string {
	return strings.ReplaceAll(privateKey, `\n`, "\n")
}

type cachedToken struct {
	access    string
	refreshAt time.Time
}

var (
	tokenMu sync.Mutex
	tokens  = map[string]cachedToken{}
)

// ResetTokens clears the process cache. Tests call it.
func ResetTokens() {
	tokenMu.Lock()
	tokens = map[string]cachedToken{}
	tokenMu.Unlock()
}

func cacheKey(account Account) string {
	sum := sha256.Sum256([]byte(NormalizeKey(account.PrivateKey) + "\x00" + account.Subject + "\x00" + account.Email))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// AccessToken returns a bearer token, reusing one until shortly before it expires.
func AccessToken(ctx context.Context, client *http.Client, account Account, now time.Time) (string, error) {
	if strings.TrimSpace(account.PrivateKey) == "" {
		return "", fmt.Errorf("calendar: private key is empty")
	}
	key := cacheKey(account)
	tokenMu.Lock()
	if hit, ok := tokens[key]; ok && now.Before(hit.refreshAt) {
		tokenMu.Unlock()
		return hit.access, nil
	}
	tokenMu.Unlock()

	assertion, err := signJWT(account, now)
	if err != nil {
		return "", err
	}
	if client == nil {
		client = http.DefaultClient
	}
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", assertion)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("calendar: token HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if parsed.AccessToken == "" {
		return "", fmt.Errorf("calendar: token response has no access_token")
	}
	if parsed.ExpiresIn <= 0 {
		parsed.ExpiresIn = 3600
	}
	refresh := now.Add(time.Duration(parsed.ExpiresIn)*time.Second - 60*time.Second)
	tokenMu.Lock()
	tokens[key] = cachedToken{access: parsed.AccessToken, refreshAt: refresh}
	tokenMu.Unlock()
	return parsed.AccessToken, nil
}

func signJWT(account Account, now time.Time) (string, error) {
	key, err := parseKey(NormalizeKey(account.PrivateKey))
	if err != nil {
		return "", err
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims := map[string]any{
		"iss":   account.Email,
		"scope": scopeList,
		"aud":   tokenAudience,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	}
	if account.Subject != "" {
		claims["sub"] = account.Subject
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(body))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return body + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func parseKey(pemText string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil, fmt.Errorf("calendar: private key is not PEM")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("calendar: private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("calendar: private key is not RSA")
	}
	return key, nil
}

// WeekBounds returns the start and end of the requested week range.
// Monday starts the week only when weekStartDay is "monday". Otherwise Sunday does.
// end is 23:59:59.999 in now's location. weeks defaults to 1.
func WeekBounds(now time.Time, weekStartDay string, weeks int) (time.Time, time.Time) {
	if weeks < 1 {
		weeks = 1
	}
	loc := now.Location()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	start := day.AddDate(0, 0, -daysBack(day.Weekday(), weekStartDay))
	last := day.AddDate(0, 0, 7*(weeks-1))
	endDay := last.AddDate(0, 0, daysForward(last.Weekday(), weekStartDay))
	end := time.Date(endDay.Year(), endDay.Month(), endDay.Day(), 23, 59, 59, int(time.Millisecond*999), loc)
	return start, end
}

func daysBack(weekday time.Weekday, weekStartDay string) int {
	wd := int(weekday)
	if weekStartDay == "monday" {
		if wd == 0 {
			return 6
		}
		return wd - 1
	}
	return wd
}

func daysForward(weekday time.Weekday, weekStartDay string) int {
	wd := int(weekday)
	if weekStartDay == "monday" {
		if wd == 0 {
			return 0
		}
		return 7 - wd
	}
	return 6 - wd
}

// Calendar is one configured calendar.
type Calendar struct {
	ID    string
	Name  string
	Color string
}

// Event is one formatted calendar event.
type Event struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Start         string `json:"start"`
	End           string `json:"end"`
	IsAllDay      bool   `json:"isAllDay"`
	CalendarID    string `json:"calendarId"`
	CalendarName  string `json:"calendarName"`
	CalendarColor string `json:"calendarColor"`
	Location      string `json:"location"`
	Attendees     any    `json:"attendees"`
	Organizer     any    `json:"organizer,omitempty"`
	Creator       any    `json:"creator,omitempty"`
	ICalUID       string `json:"iCalUID,omitempty"`
	EventType     string `json:"eventType,omitempty"`
	RecurringID   string `json:"recurringEventId,omitempty"`
	HTMLLink      string `json:"htmlLink,omitempty"`
	Created       string `json:"created,omitempty"`
	Updated       string `json:"updated,omitempty"`
}

type rawEvent struct {
	ID               string  `json:"id"`
	Summary          string  `json:"summary"`
	Description      string  `json:"description"`
	Location         string  `json:"location"`
	Attendees        any     `json:"attendees"`
	Organizer        *person `json:"organizer"`
	Creator          any     `json:"creator"`
	ICalUID          string  `json:"iCalUID"`
	EventType        string  `json:"eventType"`
	RecurringEventID string  `json:"recurringEventId"`
	HTMLLink         string  `json:"htmlLink"`
	Created          string  `json:"created"`
	Updated          string  `json:"updated"`
	Start            *when   `json:"start"`
	End              *when   `json:"end"`
	calendarID       string
	calendarName     string
	calendarColor    string
}

type person struct {
	Self  bool   `json:"self"`
	Email string `json:"email"`
}

type when struct {
	DateTime string `json:"dateTime"`
	Date     string `json:"date"`
}

// FetchEvents loads each calendar, deduplicates by iCalUID, and drops all-day
// events when showAllDay is false.
func FetchEvents(ctx context.Context, client *http.Client, token string, cals []Calendar, start, end time.Time, showAllDay bool) ([]Event, error) {
	if client == nil {
		client = http.DefaultClient
	}
	var all []rawEvent
	for _, cal := range cals {
		items, err := listEvents(ctx, client, token, cal, start, end)
		if err != nil {
			continue
		}
		all = append(all, items...)
	}
	deduped := dedupe(all)
	sortEvents(deduped)
	out := make([]Event, 0, len(deduped))
	for _, event := range deduped {
		formatted := formatEvent(event)
		if !showAllDay && formatted.IsAllDay {
			continue
		}
		out = append(out, formatted)
	}
	return out, nil
}

func listEvents(ctx context.Context, client *http.Client, token string, cal Calendar, start, end time.Time) ([]rawEvent, error) {
	u, err := url.Parse(strings.TrimRight(APIBase, "/") + "/calendars/" + url.PathEscape(cal.ID) + "/events")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("timeMin", start.UTC().Format(time.RFC3339Nano))
	q.Set("timeMax", end.UTC().Format(time.RFC3339Nano))
	q.Set("singleEvents", "true")
	q.Set("orderBy", "startTime")
	q.Set("fields", "items(id,summary,description,start,end,location,attendees,organizer,creator,iCalUID,eventType,recurringEventId,htmlLink,created,updated)")
	u.RawQuery = q.Encode()
	body, err := authedGET(ctx, client, token, u.String())
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Items []rawEvent `json:"items"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	color := cal.Color
	if color == "" {
		color = "#3b82f6"
	}
	name := cal.Name
	if name == "" {
		name = cal.ID
	}
	for i := range parsed.Items {
		parsed.Items[i].calendarID = cal.ID
		parsed.Items[i].calendarName = name
		parsed.Items[i].calendarColor = color
	}
	return parsed.Items, nil
}

func authedGET(ctx context.Context, client *http.Client, token, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar: HTTP %d", resp.StatusCode)
	}
	return body, nil
}

func dedupe(events []rawEvent) []rawEvent {
	order := []string{}
	byKey := map[string]rawEvent{}
	for _, event := range events {
		key := event.ICalUID
		if key == "" {
			key = "id:" + event.ID + ":" + event.calendarID
		}
		existing, ok := byKey[key]
		if !ok {
			byKey[key] = event
			order = append(order, key)
			continue
		}
		if isOriginal(event) && !isOriginal(existing) {
			byKey[key] = event
		}
	}
	out := make([]rawEvent, 0, len(order))
	for _, key := range order {
		out = append(out, byKey[key])
	}
	return out
}

func isOriginal(event rawEvent) bool {
	if event.Organizer == nil {
		return false
	}
	return event.Organizer.Self || event.Organizer.Email == event.calendarID
}

func sortEvents(events []rawEvent) {
	// Stable insertion sort keeps equal starts in arrival order.
	for i := 1; i < len(events); i++ {
		j := i
		for j > 0 && startMillis(events[j]) < startMillis(events[j-1]) {
			events[j], events[j-1] = events[j-1], events[j]
			j--
		}
	}
}

func startMillis(event rawEvent) int64 {
	if event.Start == nil {
		return 0
	}
	raw := event.Start.DateTime
	if raw == "" {
		raw = event.Start.Date
	}
	if raw == "" {
		return 0
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UnixMilli()
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.UnixMilli()
	}
	return 0
}

func formatEvent(event rawEvent) Event {
	start, end := "", ""
	isAllDay := true
	if event.Start != nil {
		if event.Start.DateTime != "" {
			start = event.Start.DateTime
			isAllDay = false
		} else {
			start = event.Start.Date
		}
	}
	if event.End != nil {
		if event.End.DateTime != "" {
			end = event.End.DateTime
		} else {
			end = event.End.Date
		}
	}
	attendees := event.Attendees
	if attendees == nil {
		attendees = []any{}
	}
	title := event.Summary
	if title == "" {
		title = "No Title"
	}
	var organizer any
	if event.Organizer != nil {
		organizer = event.Organizer
	}
	return Event{
		ID: event.ID, Title: title, Description: event.Description,
		Start: start, End: end, IsAllDay: isAllDay,
		CalendarID: event.calendarID, CalendarName: event.calendarName, CalendarColor: event.calendarColor,
		Location: event.Location, Attendees: attendees, Organizer: organizer, Creator: event.Creator,
		ICalUID: event.ICalUID, EventType: event.EventType, RecurringID: event.RecurringEventID,
		HTMLLink: event.HTMLLink, Created: event.Created, Updated: event.Updated,
	}
}

// ListedCalendar is one row of GET /api/calendar.
type ListedCalendar struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	AccessRole  string `json:"accessRole"`
	Primary     bool   `json:"primary"`
	Enabled     bool   `json:"enabled"`
}

// ListCalendars returns Google's calendar list, coloured from the saved config when present.
func ListCalendars(ctx context.Context, client *http.Client, token string, configured []Calendar) ([]ListedCalendar, error) {
	if client == nil {
		client = http.DefaultClient
	}
	body, err := authedGET(ctx, client, token, strings.TrimRight(APIBase, "/")+"/users/me/calendarList")
	if err != nil {
		return []ListedCalendar{}, nil
	}
	var parsed struct {
		Items []struct {
			ID              string `json:"id"`
			Summary         string `json:"summary"`
			Description     string `json:"description"`
			BackgroundColor string `json:"backgroundColor"`
			AccessRole      string `json:"accessRole"`
			Primary         bool   `json:"primary"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	enabled := map[string]Calendar{}
	for _, cal := range configured {
		enabled[cal.ID] = cal
	}
	out := make([]ListedCalendar, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		color := item.BackgroundColor
		if saved, ok := enabled[item.ID]; ok && saved.Color != "" {
			color = saved.Color
		}
		if color == "" {
			color = "#3b82f6"
		}
		role := item.AccessRole
		if role == "" {
			role = "reader"
		}
		name := item.Summary
		if name == "" {
			name = item.ID
		}
		_, isEnabled := enabled[item.ID]
		out = append(out, ListedCalendar{
			ID: item.ID, Name: name, Description: item.Description, Color: color,
			AccessRole: role, Primary: item.Primary, Enabled: isEnabled,
		})
	}
	return out, nil
}
