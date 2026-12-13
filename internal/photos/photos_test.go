package photos

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/hglattergotz/glance-go/internal/appdb"
)

func mustDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := appdb.Open(filepath.Join(t.TempDir(), "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestListNewestEmpty(t *testing.T) {
	db := mustDB(t)
	images, err := ListNewest(db)
	if err != nil {
		t.Fatal(err)
	}
	if images == nil || len(images) != 0 {
		t.Fatalf("images %#v", images)
	}
	pending, err := FindNeedingGeocode(db, 0)
	if err != nil || len(pending) != 0 {
		t.Fatalf("pending %v %v", pending, err)
	}
}

func TestSaveListAndGeocodeLifecycle(t *testing.T) {
	db := mustDB(t)
	lat, lon := 35.6, -82.55
	taken := "2024-01-15T17:00:00Z"
	city, region, regionShort, country, formatted := "Asheville", "North Carolina", "NC", "United States", "Asheville, NC"
	id, err := Save(db, Record{
		Filename: "a b.jpg", Orientation: "landscape", Width: 800, Height: 400,
		DateTaken: &taken, Latitude: &lat, Longitude: &lon,
		City: &city, Region: &region, RegionShort: &regionShort, Country: &country, FormattedAddress: &formatted,
		GeocodeStatus: "success",
	})
	if err != nil || id == 0 {
		t.Fatalf("save %d %v", id, err)
	}
	olderLat, olderLon := 1.0, 2.0
	older, err := Insert(db, "older.jpg", "portrait", 8, 10, &olderLat, &olderLon, "pending")
	if err != nil {
		t.Fatal(err)
	}
	failedLat, failedLon := 3.0, 4.0
	failed, err := Insert(db, "failed.jpg", "square", 10, 10, &failedLat, &failedLon, "failed")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "no-gps.jpg", "landscape", 4, 2, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	halfLat := 9.0
	if _, err := Insert(db, "half.jpg", "landscape", 4, 2, &halfLat, nil, "pending"); err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "older.jpg", "portrait", 8, 10, &olderLat, &olderLon, "pending"); err == nil {
		t.Fatal("duplicate filename was accepted")
	}
	if _, err := db.Exec(`UPDATE photos SET created_at = '2020-01-01 00:00:00' WHERE id = ?`, older); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE photos SET created_at = '2021-06-01 00:00:00' WHERE id = ?`, failed); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE photos SET created_at = '2024-01-01 00:00:00' WHERE filename = 'a b.jpg'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE photos SET created_at = '2019-01-01 00:00:00' WHERE filename IN ('no-gps.jpg', 'half.jpg')`); err != nil {
		t.Fatal(err)
	}

	images, err := ListNewest(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 5 {
		t.Fatalf("count %d", len(images))
	}
	if images[0].Filename != "a b.jpg" || images[0].Path != "/api/slideshow/image/a%20b.jpg" || images[0].ThumbnailPath != "/api/slideshow/thumbnail/a%20b.jpg" {
		t.Fatalf("newest %+v", images[0])
	}
	if images[0].DateTaken == nil || *images[0].DateTaken != taken || images[0].City == nil || *images[0].City != city || images[0].RegionShort == nil || *images[0].RegionShort != "NC" {
		t.Fatalf("place %+v", images[0])
	}
	var bare Image
	for _, img := range images {
		if img.Filename == "no-gps.jpg" {
			bare = img
		}
	}
	if bare.Filename == "" || bare.DateTaken != nil || bare.City != nil || bare.Country != nil || bare.Width != 4 {
		t.Fatalf("null fields %+v", bare)
	}

	status, err := Status(db, id)
	if err != nil || status != "success" {
		t.Fatalf("status %s %v", status, err)
	}
	noGPS, err := Status(db, idByName(t, db, "no-gps.jpg"))
	if err != nil || noGPS != "no_gps" {
		t.Fatalf("default status %s %v", noGPS, err)
	}
	if _, err := Status(db, 99999); err == nil {
		t.Fatal("missing photo returned a status")
	}

	pending, err := FindNeedingGeocode(db, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 || pending[0].Filename != "older.jpg" || pending[1].Filename != "failed.jpg" {
		t.Fatalf("pending %+v", pending)
	}
	limited, err := FindNeedingGeocode(db, 1)
	if err != nil || len(limited) != 1 || limited[0].ID != older || limited[0].Latitude != 1 || limited[0].Longitude != 2 {
		t.Fatalf("limit %+v %v", limited, err)
	}

	if err := UpdateGeocode(db, older, nil, nil, nil, nil, nil, "success"); err != nil {
		t.Fatal(err)
	}
	var cityOut *string
	var geo string
	if err := db.QueryRow(`SELECT city, geocode_status FROM photos WHERE id = ?`, older).Scan(&cityOut, &geo); err != nil {
		t.Fatal(err)
	}
	if cityOut != nil || geo != "success" {
		t.Fatalf("zero results city %v status %s", cityOut, geo)
	}
	nextCity := "Town"
	if err := UpdateGeocode(db, failed, &nextCity, nil, nil, nil, nil, "success"); err != nil {
		t.Fatal(err)
	}
	if got, err := Status(db, failed); err != nil || got != "success" {
		t.Fatalf("updated status %s %v", got, err)
	}
	var storedCity string
	if err := db.QueryRow(`SELECT city FROM photos WHERE id = ?`, failed).Scan(&storedCity); err != nil || storedCity != "Town" {
		t.Fatalf("city %q %v", storedCity, err)
	}
	if err := UpdateStatus(db, failed, "failed"); err != nil {
		t.Fatal(err)
	}
	if got, err := Status(db, failed); err != nil || got != "failed" {
		t.Fatalf("status %s %v", got, err)
	}
	if err := DeleteByFilename(db, "failed.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, err := Status(db, failed); err == nil {
		t.Fatal("deleted photo still has a status")
	}
	left, err := ListNewest(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 4 {
		t.Fatalf("after delete %d", len(left))
	}
	for _, img := range left {
		if img.Filename == "failed.jpg" {
			t.Fatal("deleted filename is still listed")
		}
	}
}

func idByName(t *testing.T, db *sql.DB, name string) int {
	t.Helper()
	var id int
	if err := db.QueryRow(`SELECT id FROM photos WHERE filename = ?`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
