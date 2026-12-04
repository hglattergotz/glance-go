package appdb

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestFreshDatabaseHasFrozenShape(t *testing.T) {
	db := openTemp(t)
	for _, col := range []string{"region_short", "orientation", "geocode_status"} {
		ok, err := columnExists(db, "photos", col)
		if err != nil || !ok {
			t.Fatalf("photos.%s exists %v err %v", col, ok, err)
		}
	}
	for _, col := range []string{"prep_time_minutes", "equipment", "notes", "servings"} {
		ok, err := columnExists(db, "recipes", col)
		if err != nil || !ok {
			t.Fatalf("recipes.%s exists %v err %v", col, ok, err)
		}
	}
	var mode string
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Fatalf("journal %s", mode)
	}
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(new(int)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO photos (filename, orientation, width, height, geocode_status) VALUES ('a.jpg', 'landscape', 10, 10, 'skipped')`); err == nil {
		t.Fatal("skipped is not a geocode status")
	}
	if _, err := db.Exec(`INSERT INTO photos (filename, orientation, width, height) VALUES ('b.jpg', 'landscape', 10, 10)`); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := db.QueryRow(`SELECT geocode_status FROM photos WHERE filename = 'b.jpg'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "no_gps" {
		t.Fatalf("default status %s", status)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Ping(db); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationAddsMissingColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glance.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = raw.Exec(`
		CREATE TABLE photos (
		  id INTEGER PRIMARY KEY,
		  filename TEXT NOT NULL UNIQUE,
		  orientation TEXT NOT NULL,
		  width INTEGER NOT NULL,
		  height INTEGER NOT NULL,
		  date_taken TEXT,
		  latitude REAL,
		  longitude REAL,
		  city TEXT,
		  region TEXT,
		  country TEXT,
		  formatted_address TEXT,
		  geocode_status TEXT NOT NULL DEFAULT 'no_gps',
		  created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE recipes (
		  id INTEGER PRIMARY KEY,
		  title TEXT NOT NULL,
		  ingredients TEXT NOT NULL,
		  instructions TEXT NOT NULL,
		  source_type TEXT NOT NULL,
		  created_at TEXT NOT NULL DEFAULT (datetime('now')),
		  updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL DEFAULT (datetime('now')));
		CREATE TABLE recipe_tags (recipe_id INTEGER NOT NULL, tag_id INTEGER NOT NULL, PRIMARY KEY (recipe_id, tag_id));
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, col := range []string{"region_short"} {
		ok, err := columnExists(db, "photos", col)
		if err != nil || !ok {
			t.Fatalf("photos.%s", col)
		}
	}
	for _, col := range []string{"prep_time_minutes", "cook_time_minutes", "total_time_minutes", "timing_source", "timing_notes", "servings", "equipment", "notes"} {
		ok, err := columnExists(db, "recipes", col)
		if err != nil || !ok {
			t.Fatalf("recipes.%s missing", col)
		}
	}
	var name string
	if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE name = 'idx_recipes_total_time'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
}

func TestPingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glance.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := PingFile(path); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(t.TempDir(), "glance.db")
	if err := os.WriteFile(bad, []byte("not a database"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := PingFile(bad); err == nil {
		t.Fatal("expected corrupt file to fail")
	}
}

func openTemp(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
