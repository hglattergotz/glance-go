package backup

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/appdb"
	"github.com/hglattergotz/glance-go/internal/lockfile"
)

func TestFileNameAndImpossibleDates(t *testing.T) {
	when := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)
	if got := FileName(when); got != "glance_20261204.db" {
		t.Fatalf("name %s", got)
	}
	if _, ok := ParseDate("glance_20260231.db", time.UTC); ok {
		t.Fatal("feb 31 accepted")
	}
	if _, ok := ParseDate("glance_20261301.db", time.UTC); ok {
		t.Fatal("month 13 accepted")
	}
	if _, ok := ParseDate("manual-20261204T150000.db", time.UTC); ok {
		t.Fatal("manual name parsed as nightly")
	}
	if _, ok := ParseDate("glance_20261204.db.bak", time.UTC); ok {
		t.Fatal("suffix accepted")
	}
	got, ok := ParseDate("glance_20261204.db", time.UTC)
	if !ok || got.Day() != 4 || got.Month() != time.December {
		t.Fatalf("parsed %v %v", got, ok)
	}
}

func TestMsUntilNextRunNeverZero(t *testing.T) {
	loc := time.UTC
	onHour := time.Date(2026, 12, 4, 2, 0, 0, 0, loc)
	if d := MsUntilNextRun(onHour, 2); d != 24*time.Hour {
		t.Fatalf("on the hour: %s", d)
	}
	before := time.Date(2026, 12, 4, 1, 59, 0, 0, loc)
	if d := MsUntilNextRun(before, 2); d != time.Minute || d <= 0 {
		t.Fatalf("before: %s", d)
	}
	after := time.Date(2026, 12, 4, 2, 0, 0, 1, loc)
	if d := MsUntilNextRun(after, 2); d <= 0 || d >= 24*time.Hour {
		t.Fatalf("just after: %s", d)
	}
}

func TestPruneKeepsBoundaryAndIgnoresManual(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	keep := []string{"glance_20261127.db", "glance_20261204.db", "manual-keep.db", "notes.txt"}
	drop := "glance_20261126.db"
	for _, name := range append(keep, drop) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "glance_20200101.db"), 0o755); err != nil {
		t.Fatal(err)
	}
	pruned := Prune(dir, 7, now)
	if len(pruned) != 1 || pruned[0] != drop {
		t.Fatalf("pruned %v", pruned)
	}
	for _, name := range keep {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("removed %s", name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "glance_20200101.db")); err != nil {
		t.Fatal("directory backup name was removed")
	}
}

func TestSnapshotIncludesWALAndReplacesSameDay(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "glance.db")
	db, err := appdb.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`PRAGMA wal_autocheckpoint = 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE marker (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO marker VALUES (7)`); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC)
	backups := filepath.Join(dir, "backups")
	first := Run(db, backups, when, 7, false)
	if !first.Success {
		t.Fatal(first.Error)
	}
	assertMarker(t, first.Path, 7)
	if _, err := db.Exec(`UPDATE marker SET n = 8`); err != nil {
		t.Fatal(err)
	}
	second := Run(db, backups, when, 7, false)
	if !second.Success || second.Path != first.Path {
		t.Fatalf("same-day path %s %s err %s", first.Path, second.Path, second.Error)
	}
	assertMarker(t, second.Path, 8)
	matches, _ := filepath.Glob(filepath.Join(backups, "*.tmp"))
	if len(matches) != 0 {
		t.Fatalf("temp left %v", matches)
	}
	manual := Run(db, backups, when, 7, true)
	if !manual.Success || filepath.Base(manual.Path) != "manual-20261204T030000.db" {
		t.Fatalf("manual %+v", manual)
	}
	if _, err := os.Stat(first.Path); err != nil {
		t.Fatal("nightly file removed by manual backup")
	}
}

func TestFailureDoesNotPrune(t *testing.T) {
	dir := t.TempDir()
	db, err := appdb.Open(filepath.Join(dir, "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	backups := filepath.Join(dir, "backups")
	if err := os.MkdirAll(backups, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(backups, "glance_20200101.db")
	if err := os.WriteFile(old, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC)
	result := Run(db, backups, when, 7, false)
	if result.Success || len(result.Pruned) != 0 {
		t.Fatalf("result %+v", result)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatal("pruned after failure")
	}
}

func TestAlreadyRunning(t *testing.T) {
	unlock := Hold()
	defer unlock()
	result := Run(nil, t.TempDir(), time.Now(), 7, true)
	if result.Success || result.Error != "already running" || len(result.Pruned) != 0 {
		t.Fatalf("%+v", result)
	}
}

func TestRestoreRefusesWhileLockedAndDropsWAL(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "glance.db")
	db, err := appdb.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE marker (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO marker VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	backups := filepath.Join(dir, "backups")
	snap := Run(db, backups, time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC), 7, true)
	if !snap.Success {
		t.Fatal(snap.Error)
	}
	if _, err := db.Exec(`UPDATE marker SET n = 2`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := os.WriteFile(dbPath+"-wal", []byte("wal"), 0o644); err != nil {
		t.Fatal(err)
	}
	lock, err := lockfile.Acquire(filepath.Join(dir, "glance.lock"))
	if err != nil {
		t.Fatal(err)
	}
	err = Restore(dir, dbPath, snap.Path)
	if err == nil || !contains(err.Error(), "server is running") {
		t.Fatalf("err %v", err)
	}
	_ = lock.Close()
	if err := Restore(dir, dbPath, snap.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dbPath + "-wal"); !os.IsNotExist(err) {
		t.Fatal("wal sidecar still present")
	}
	opened, err := appdb.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	assertMarkerDB(t, opened, 1)
}

func assertMarker(t *testing.T, path string, want int) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	assertMarkerDB(t, db, want)
}

func assertMarkerDB(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT n FROM marker`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Fatalf("marker %d", n)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()))
}
