package backup

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/appdb"
)

// TestPortedFromNode carries the db-backup cases that exercise the real task.
// The three scheduler cases live in the api package, next to StartJobs.
func TestPortedFromNode(t *testing.T) {
	aug9 := time.Date(2026, 8, 9, 2, 0, 0, 0, Zone)
	jan5 := time.Date(2026, 1, 5, 2, 0, 0, 0, Zone)

	t.Run("formats the date as glance_YYYYMMDD.db in local time", func(t *testing.T) {
		if FileName(aug9) != "glance_20260809.db" {
			t.Fatal(FileName(aug9))
		}
	})
	t.Run("zero-pads single digit months and days", func(t *testing.T) {
		if FileName(jan5) != "glance_20260105.db" {
			t.Fatal(FileName(jan5))
		}
	})
	t.Run("parses a well formed backup filename", func(t *testing.T) {
		date, ok := ParseDate("glance_20260809.db", Zone)
		if !ok || date.Year() != 2026 || date.Month() != time.August || date.Day() != 9 {
			t.Fatalf("%v %v", date, ok)
		}
	})
	t.Run("rejects anything that is not exactly a backup filename", func(t *testing.T) {
		rejected := []string{
			"glance.db", "glance_2026080.db", "glance_202608091.db", "glance_20260809.db.tmp",
			"glance_20260809.sqlite", "notes_20260809.db", "x-glance_20260809.db",
			"glance_20260809.db-wal", "config.json",
		}
		for _, name := range rejected {
			if _, ok := ParseDate(name, Zone); ok {
				t.Fatal(name)
			}
		}
	})
	t.Run("rejects filenames whose date is not a real calendar date", func(t *testing.T) {
		for _, name := range []string{"glance_20260231.db", "glance_20261301.db", "glance_20260800.db"} {
			if _, ok := ParseDate(name, Zone); ok {
				t.Fatal(name)
			}
		}
	})
	t.Run("schedules later the same day when the hour has not passed", func(t *testing.T) {
		now := time.Date(2026, 8, 9, 0, 30, 0, 0, Zone)
		if MsUntilNextRun(now, 2) != 90*time.Minute {
			t.Fatal(MsUntilNextRun(now, 2))
		}
	})
	t.Run("schedules the next day when the hour has passed", func(t *testing.T) {
		now := time.Date(2026, 8, 9, 3, 0, 0, 0, Zone)
		if MsUntilNextRun(now, 2) != 23*time.Hour {
			t.Fatal(MsUntilNextRun(now, 2))
		}
	})
	t.Run("never returns zero when called exactly on the hour", func(t *testing.T) {
		delay := MsUntilNextRun(aug9, 2)
		if delay != 24*time.Hour {
			t.Fatal(delay)
		}
	})

	t.Run("produces a readable SQLite database containing the source data", func(t *testing.T) {
		db, dir := openWidgets(t)
		if _, err := db.Exec(`INSERT INTO widgets (name) VALUES ('sprocket'), ('flange')`); err != nil {
			t.Fatal(err)
		}
		result := Run(db, filepath.Join(dir, "backups"), aug9, 7, false)
		if !result.Success || result.Path != filepath.Join(dir, "backups", "glance_20260809.db") {
			t.Fatalf("%+v", result)
		}
		if names := widgetNames(t, result.Path); !slices.Equal(names, []string{"sprocket", "flange"}) {
			t.Fatal(names)
		}
	})
	t.Run("captures rows still sitting in the WAL, which a plain file copy would miss", func(t *testing.T) {
		db, dir := openWidgets(t)
		if _, err := db.Exec(`PRAGMA wal_autocheckpoint = 0`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO widgets (name) VALUES ('uncheckpointed')`); err != nil {
			t.Fatal(err)
		}
		result := Run(db, filepath.Join(dir, "backups"), aug9, 7, false)
		if !result.Success || widgetCount(t, result.Path) != 1 {
			t.Fatalf("%+v", result)
		}
	})
	t.Run("creates the backup directory if it does not exist", func(t *testing.T) {
		db, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		if _, err := os.Stat(backupDir); !os.IsNotExist(err) {
			t.Fatal(err)
		}
		result := Run(db, backupDir, aug9, 7, false)
		if !result.Success {
			t.Fatal(result.Error)
		}
		if _, err := os.Stat(backupDir); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("leaves no temp file behind", func(t *testing.T) {
		db, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		if result := Run(db, backupDir, aug9, 7, false); !result.Success {
			t.Fatal(result.Error)
		}
		entries, err := os.ReadDir(backupDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".tmp") {
				t.Fatal(entry.Name())
			}
		}
	})
	t.Run("replaces an existing backup for the same day", func(t *testing.T) {
		db, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		if result := Run(db, backupDir, aug9, 7, false); !result.Success {
			t.Fatal(result.Error)
		}
		if _, err := db.Exec(`INSERT INTO widgets (name) VALUES ('added-later')`); err != nil {
			t.Fatal(err)
		}
		second := Run(db, backupDir, aug9, 7, false)
		if !second.Success || widgetCount(t, second.Path) != 1 {
			t.Fatalf("%+v", second)
		}
	})
	t.Run("prunes old backups as part of the run", func(t *testing.T) {
		db, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"glance_20260701.db", "glance_20260808.db"} {
			if err := os.WriteFile(filepath.Join(backupDir, name), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		result := Run(db, backupDir, aug9, 7, false)
		if !slices.Equal(result.Pruned, []string{"glance_20260701.db"}) {
			t.Fatal(result.Pruned)
		}
		if names := dirNames(t, backupDir); !slices.Equal(names, []string{"glance_20260808.db", "glance_20260809.db"}) {
			t.Fatal(names)
		}
	})
	t.Run("does not throw when the backup fails, and reports the failure", func(t *testing.T) {
		_, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		result := Run(nil, backupDir, aug9, 7, false)
		if result.Success || !strings.Contains(result.Error, "database is not open") {
			t.Fatalf("%+v", result)
		}
		if _, err := os.Stat(filepath.Join(backupDir, "glance_20260809.db")); !os.IsNotExist(err) {
			t.Fatal(err)
		}
	})
	t.Run("does not prune when the backup fails", func(t *testing.T) {
		_, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			t.Fatal(err)
		}
		old := filepath.Join(backupDir, "glance_20260701.db")
		if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
		if result := Run(nil, backupDir, aug9, 7, false); result.Success || len(result.Pruned) != 0 {
			t.Fatalf("%+v", result)
		}
		if _, err := os.Stat(old); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("recovers on the next run after a failure", func(t *testing.T) {
		db, dir := openWidgets(t)
		backupDir := filepath.Join(dir, "backups")
		failed := Run(nil, backupDir, aug9, 7, false)
		if failed.Success {
			t.Fatal("nil db succeeded")
		}
		recovered := Run(db, backupDir, aug9.AddDate(0, 0, 1), 7, false)
		if !recovered.Success {
			t.Fatal(recovered.Error)
		}
	})

	t.Run("keeps backups inside the retention window and removes those outside it", func(t *testing.T) {
		dir := t.TempDir()
		inside := []string{"glance_20260809.db", "glance_20260805.db", "glance_20260802.db"}
		outside := []string{"glance_20260801.db", "glance_20260731.db", "glance_20250809.db"}
		for _, name := range append(append([]string{}, inside...), outside...) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		pruned := append([]string{}, Prune(dir, 7, aug9)...)
		slices.Sort(pruned)
		want := append([]string{}, outside...)
		slices.Sort(want)
		if !slices.Equal(pruned, want) {
			t.Fatalf("pruned %v", pruned)
		}
		if names := dirNames(t, dir); !slices.Equal(names, sorted(inside)) {
			t.Fatal(names)
		}
	})
	t.Run("keeps a backup dated exactly at the window boundary", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "glance_20260802.db"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if pruned := Prune(dir, 7, aug9); len(pruned) != 0 {
			t.Fatal(pruned)
		}
		if _, err := os.Stat(filepath.Join(dir, "glance_20260802.db")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("ignores files that do not match the naming pattern", func(t *testing.T) {
		dir := t.TempDir()
		bystanders := []string{
			"glance.db", "glance_20260101.db.tmp", "glance_20260101.sqlite", "glance_20260101.db-wal",
			"glance_2026010.db", "notes_20260101.db", "README.txt", ".keep",
		}
		for _, name := range bystanders {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if pruned := Prune(dir, 7, aug9); len(pruned) != 0 {
			t.Fatal(pruned)
		}
		if names := dirNames(t, dir); !slices.Equal(names, sorted(bystanders)) {
			t.Fatal(names)
		}
	})
	t.Run("ignores directories that happen to match the pattern", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "glance_20250101.db"), 0o755); err != nil {
			t.Fatal(err)
		}
		if pruned := Prune(dir, 7, aug9); len(pruned) != 0 {
			t.Fatal(pruned)
		}
		info, err := os.Stat(filepath.Join(dir, "glance_20250101.db"))
		if err != nil || !info.IsDir() {
			t.Fatal(err)
		}
	})
	t.Run("returns nothing when the backup directory does not exist", func(t *testing.T) {
		if pruned := Prune(filepath.Join(t.TempDir(), "nope"), 7, aug9); len(pruned) != 0 {
			t.Fatal(pruned)
		}
	})
	t.Run("handles an empty backup directory", func(t *testing.T) {
		if pruned := Prune(t.TempDir(), 7, aug9); len(pruned) != 0 {
			t.Fatal(pruned)
		}
	})
	t.Run("keeps exactly the last retentionDays + 1 daily backups", func(t *testing.T) {
		dir := t.TempDir()
		for i := 0; i < 30; i++ {
			name := FileName(aug9.AddDate(0, 0, -i))
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		Prune(dir, 7, aug9)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 8 {
			t.Fatal(len(entries))
		}
	})
}

func openWidgets(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := appdb.Open(filepath.Join(dir, "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	return db, dir
}

func widgetNames(t *testing.T, path string) []string {
	t.Helper()
	db := openRead(t, path)
	defer db.Close()
	rows, err := db.Query(`SELECT name FROM widgets ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return names
}

func widgetCount(t *testing.T, path string) int {
	t.Helper()
	db := openRead(t, path)
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM widgets`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func openRead(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func sorted(in []string) []string {
	out := append([]string{}, in...)
	slices.Sort(out)
	return out
}
