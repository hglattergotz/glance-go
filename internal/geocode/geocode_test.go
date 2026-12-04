package geocode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/hglattergotz/glance-go/internal/appdb"
	"github.com/hglattergotz/glance-go/internal/photos"
)

func TestZeroResultsIsSuccessAndFailureStaysFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		latlng := r.URL.Query().Get("latlng")
		if latlng == "1,2" {
			_, _ = w.Write([]byte(`{"status":"ZERO_RESULTS","results":[]}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	prev := Endpoint
	Endpoint = srv.URL
	t.Cleanup(func() { Endpoint = prev })

	db, err := appdb.Open(filepath.Join(t.TempDir(), "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	lat, lon := 1.0, 2.0
	zeroID, err := photos.Insert(db, "ocean.jpg", "landscape", 10, 8, &lat, &lon, "pending")
	if err != nil {
		t.Fatal(err)
	}
	badLat, badLon := 9.0, 9.0
	badID, err := photos.Insert(db, "bad.jpg", "landscape", 10, 8, &badLat, &badLon, "pending")
	if err != nil {
		t.Fatal(err)
	}
	stats := Retry(context.Background(), db, "key", srv.Client(), 50, 0)
	if stats.Skipped || stats.Processed != 2 || stats.Succeeded != 1 || stats.Failed != 1 {
		t.Fatalf("%+v", stats)
	}
	status, err := photos.Status(db, zeroID)
	if err != nil || status != "success" {
		t.Fatalf("zero status %s err %v", status, err)
	}
	var city *string
	if err := db.QueryRow(`SELECT city FROM photos WHERE id = ?`, zeroID).Scan(&city); err != nil {
		t.Fatal(err)
	}
	if city != nil {
		t.Fatalf("city %v", *city)
	}
	status, err = photos.Status(db, badID)
	if err != nil || status != "failed" {
		t.Fatalf("failed status %s err %v", status, err)
	}
	again := Retry(context.Background(), db, "key", srv.Client(), 50, 0)
	if again.Failed != 1 || again.Succeeded != 0 {
		t.Fatalf("retry did not keep the failed row: %+v", again)
	}
}

func TestSkipWithoutKey(t *testing.T) {
	db, err := appdb.Open(filepath.Join(t.TempDir(), "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	lat, lon := 1.0, 1.0
	id, err := photos.Insert(db, "a.jpg", "portrait", 8, 10, &lat, &lon, "pending")
	if err != nil {
		t.Fatal(err)
	}
	stats := Retry(context.Background(), db, "", nil, 50, 0)
	if !stats.Skipped || stats.Processed != 0 {
		t.Fatalf("%+v", stats)
	}
	status, _ := photos.Status(db, id)
	if status != "pending" {
		t.Fatalf("status changed to %s", status)
	}
}

func TestReverseParsesRegionShort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("result_type") == "" || r.URL.Query().Get("key") == "" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"formatted_address":"Town, State","address_components":[
			{"long_name":"Town","short_name":"Town","types":["postal_town"]},
			{"long_name":"City","short_name":"City","types":["locality"]},
			{"long_name":"California","short_name":"CA","types":["administrative_area_level_1"]},
			{"long_name":"United States","short_name":"US","types":["country"]}
		]}]}`))
	}))
	t.Cleanup(srv.Close)
	prev := Endpoint
	Endpoint = srv.URL
	t.Cleanup(func() { Endpoint = prev })
	got, err := Reverse(context.Background(), srv.Client(), 1, 2, "key")
	if err != nil {
		t.Fatal(err)
	}
	if deref(got.City) != "City" || deref(got.Region) != "California" || deref(got.RegionShort) != "CA" || deref(got.Country) != "United States" {
		t.Fatalf("%+v", got)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
