package calendar

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeekStartsMondayOnlyWhenAsked(t *testing.T) {
	friday := time.Date(2026, 12, 4, 15, 4, 0, 0, time.UTC)
	start, end := WeekBounds(friday, "monday", 1)
	if start.Weekday() != time.Monday || start.Day() != 30 || start.Month() != time.November {
		t.Fatalf("monday start %s", start)
	}
	if end.Weekday() != time.Sunday || end.Day() != 6 || end.Hour() != 23 || end.Nanosecond() != int(time.Millisecond*999) {
		t.Fatalf("monday end %s", end)
	}
	start, end = WeekBounds(friday, "sunday", 1)
	if start.Weekday() != time.Sunday || start.Day() != 29 {
		t.Fatalf("sunday start %s", start)
	}
	if end.Day() != 5 || end.Weekday() != time.Saturday {
		t.Fatalf("sunday end %s", end)
	}
}

func TestShowAllDayFilterAndDedup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[
			{"id":"all","summary":"Holiday","start":{"date":"2026-12-04"},"end":{"date":"2026-12-05"},"iCalUID":"all-1"},
			{"id":"meet","summary":"Meet","start":{"dateTime":"2026-12-04T15:00:00Z"},"end":{"dateTime":"2026-12-04T16:00:00Z"},"iCalUID":"meet-1","organizer":{"email":"other"}},
			{"id":"meet-copy","summary":"Meet copy","start":{"dateTime":"2026-12-04T15:00:00Z"},"end":{"dateTime":"2026-12-04T16:00:00Z"},"iCalUID":"meet-1","organizer":{"self":true}}
		]}`))
	}))
	t.Cleanup(srv.Close)
	prev := APIBase
	APIBase = srv.URL
	t.Cleanup(func() { APIBase = prev })
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 5, 23, 59, 59, 0, time.UTC)
	cals := []Calendar{{ID: "cal", Name: "Home", Color: "#fff"}}
	events, err := FetchEvents(context.Background(), srv.Client(), "token", cals, start, end, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Title != "Meet copy" || events[0].IsAllDay {
		t.Fatalf("%+v", events)
	}
	all, err := FetchEvents(context.Background(), srv.Client(), "token", cals, start, end, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("expected the all-day event too: %+v", all)
	}
}

func TestTokenCacheFollowsTheKey(t *testing.T) {
	ResetTokens()
	t.Cleanup(ResetTokens)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
	}))
	t.Cleanup(srv.Close)
	prev := TokenURL
	TokenURL = srv.URL
	t.Cleanup(func() { TokenURL = prev })
	key := pemKey(t)
	account := Account{Email: "svc@example.com", PrivateKey: key, Subject: "user@example.com"}
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	if _, err := AccessToken(context.Background(), srv.Client(), account, now); err != nil {
		t.Fatal(err)
	}
	if _, err := AccessToken(context.Background(), srv.Client(), account, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls %d", calls.Load())
	}
	other := pemKey(t)
	account.PrivateKey = other
	if _, err := AccessToken(context.Background(), srv.Client(), account, now); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("changed key did not refresh: %d", calls.Load())
	}
}

func pemKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	block := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return string(block)
}
