// Package appdb opens glance.db with the schema the Node app already uses.
// Migrations are idempotent. A failure is logged and skipped so a new
// column does not stop the process.
package appdb

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// SchemaSQL is the CREATE block from the Node app's server/db/index.ts.
// region_short is in this CREATE. Databases created before that column
// still receive it from the add_region_short migration.
const SchemaSQL = `
CREATE TABLE IF NOT EXISTS photos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL UNIQUE,
  orientation TEXT NOT NULL CHECK (orientation IN ('landscape', 'portrait', 'square')),
  width INTEGER NOT NULL,
  height INTEGER NOT NULL,
  date_taken TEXT,
  latitude REAL,
  longitude REAL,
  city TEXT,
  region TEXT,
  region_short TEXT,
  country TEXT,
  formatted_address TEXT,
  geocode_status TEXT NOT NULL DEFAULT 'no_gps'
    CHECK (geocode_status IN ('success', 'pending', 'failed', 'no_gps')),
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_photos_orientation ON photos(orientation);
CREATE INDEX IF NOT EXISTS idx_photos_geocode_status ON photos(geocode_status);
CREATE INDEX IF NOT EXISTS idx_photos_country ON photos(country);
CREATE INDEX IF NOT EXISTS idx_photos_city ON photos(city);
CREATE INDEX IF NOT EXISTS idx_photos_date_taken ON photos(date_taken);

CREATE TABLE IF NOT EXISTS recipes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  ingredients TEXT NOT NULL,
  instructions TEXT NOT NULL,
  source_type TEXT NOT NULL CHECK (source_type IN ('image', 'text', 'url')),
  original_language TEXT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_recipes_title ON recipes(title);

CREATE TABLE IF NOT EXISTS tags (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_tags_name ON tags(name);

CREATE TABLE IF NOT EXISTS recipe_tags (
  recipe_id INTEGER NOT NULL,
  tag_id INTEGER NOT NULL,
  PRIMARY KEY (recipe_id, tag_id),
  FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE,
  FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);
`

// Open creates the parent directory, opens SQLite, and runs migrations.
func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(30000)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	dsn := "file:" + abs + "?" + q.Encode()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if err := applyPragmas(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func applyPragmas(db *sql.DB) error {
	stmts := []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA foreign_keys=ON`,
		`PRAGMA busy_timeout=30000`,
		`PRAGMA synchronous=NORMAL`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("appdb: %s: %w", s, err)
		}
	}
	return nil
}

// PingFile opens path, checks SELECT 1, and closes it.
// Open also applies the idempotent migrations.
func PingFile(path string) error {
	db, err := Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	return Ping(db)
}

// Ping runs SELECT 1.
func Ping(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("database is not open")
	}
	var n int
	if err := db.QueryRow(`SELECT 1`).Scan(&n); err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("database check returned %d", n)
	}
	return nil
}

// Migrate applies the frozen schema and the four idempotent migrations.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(SchemaSQL); err != nil {
		return fmt.Errorf("appdb: schema: %w", err)
	}
	migrations := []struct {
		name string
		fn   func(*sql.DB) error
	}{
		{"add_region_short", migrateRegionShort},
		{"add_recipe_timing", migrateRecipeTiming},
		{"add_recipe_timing_index", migrateRecipeTimingIndex},
		{"add_recipe_equipment_notes", migrateEquipmentNotes},
	}
	for _, m := range migrations {
		if err := m.fn(db); err != nil {
			log.Printf("appdb: migration %s skipped: %v", m.name, err)
		}
	}
	return nil
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func migrateRegionShort(db *sql.DB) error {
	ok, err := columnExists(db, "photos", "region_short")
	if err != nil || ok {
		return err
	}
	_, err = db.Exec(`ALTER TABLE photos ADD COLUMN region_short TEXT`)
	return err
}

func migrateRecipeTiming(db *sql.DB) error {
	cols := []struct {
		name string
		ddl  string
	}{
		{"prep_time_minutes", `ALTER TABLE recipes ADD COLUMN prep_time_minutes INTEGER`},
		{"cook_time_minutes", `ALTER TABLE recipes ADD COLUMN cook_time_minutes INTEGER`},
		{"total_time_minutes", `ALTER TABLE recipes ADD COLUMN total_time_minutes INTEGER`},
		{"timing_source", `ALTER TABLE recipes ADD COLUMN timing_source TEXT`},
		{"timing_notes", `ALTER TABLE recipes ADD COLUMN timing_notes TEXT`},
		{"servings", `ALTER TABLE recipes ADD COLUMN servings TEXT`},
	}
	for _, c := range cols {
		ok, err := columnExists(db, "recipes", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := db.Exec(c.ddl); err != nil {
			return err
		}
	}
	return nil
}

func migrateRecipeTimingIndex(db *sql.DB) error {
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'index' AND name = 'idx_recipes_total_time'`).Scan(&name)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_recipes_total_time ON recipes(total_time_minutes)`)
	return err
}

func migrateEquipmentNotes(db *sql.DB) error {
	cols := []struct {
		name string
		ddl  string
	}{
		{"equipment", `ALTER TABLE recipes ADD COLUMN equipment TEXT DEFAULT '[]'`},
		{"notes", `ALTER TABLE recipes ADD COLUMN notes TEXT DEFAULT '[]'`},
	}
	for _, c := range cols {
		ok, err := columnExists(db, "recipes", c.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := db.Exec(c.ddl); err != nil {
			return err
		}
	}
	return nil
}

// DBPath resolves glance.db. DATABASE_PATH overrides the data directory.
func DBPath(dataDir, databasePath string) string {
	if strings.TrimSpace(databasePath) != "" {
		return databasePath
	}
	return filepath.Join(dataDir, "glance.db")
}
