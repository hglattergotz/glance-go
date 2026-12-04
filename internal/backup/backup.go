// Package backup snapshots glance.db and prunes old nightly files.
// The snapshot is taken with VACUUM INTO so rows that are still in the
// WAL are included. A failed run does not delete older backups.
package backup

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const (
	// Hour is the local hour of the nightly run.
	Hour = 2
	// RetentionDays is how many days of nightly backups are kept.
	// The file from that many days ago is kept, so a steady run holds
	// RetentionDays+1 files.
	RetentionDays = 7
)

// Zone is the clock the nightly filename and schedule use.
var Zone = mustZone()

func mustZone() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.Local
	}
	return loc
}

var (
	namePattern = regexp.MustCompile(`^glance_(\d{4})(\d{2})(\d{2})\.db$`)
	runMu       sync.Mutex
)

// Result is one backup attempt. Pruned is empty when the attempt failed.
type Result struct {
	Success bool
	Path    string
	Pruned  []string
	Error   string
}

// FileName is the nightly name for the calendar day of t, in t's location.
func FileName(t time.Time) string {
	return fmt.Sprintf("glance_%04d%02d%02d.db", t.Year(), int(t.Month()), t.Day())
}

// ManualFileName is an on-demand backup. Prune ignores this prefix.
func ManualFileName(t time.Time) string {
	return fmt.Sprintf("manual-%s.db", t.Format("20060102T150405"))
}

// ParseDate returns the local midnight of a nightly filename.
// Anything that is not glance_YYYYMMDD.db with a real calendar date is rejected.
func ParseDate(filename string, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = time.Local
	}
	m := namePattern.FindStringSubmatch(filename)
	if m == nil {
		return time.Time{}, false
	}
	year, _ := strconv.Atoi(m[1])
	month, _ := strconv.Atoi(m[2])
	day, _ := strconv.Atoi(m[3])
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
	if d.Year() != year || int(d.Month()) != month || d.Day() != day {
		return time.Time{}, false
	}
	return d, true
}

// MsUntilNextRun is the wait until the next hour:00 local time.
// It is always greater than zero, including when now is exactly on that hour.
func MsUntilNextRun(now time.Time, hour int) time.Duration {
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next.Sub(now)
}

// Prune deletes nightly files strictly older than retentionDays.
// manual-* files, directories, and names that are not real dates stay.
func Prune(dir string, retentionDays int, now time.Time) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	loc := now.Location()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	cutoff := start.AddDate(0, 0, -retentionDays)
	var pruned []string
	for _, entry := range entries {
		date, ok := ParseDate(entry.Name(), loc)
		if !ok || !date.Before(cutoff) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if err := os.Remove(path); err != nil {
			continue
		}
		pruned = append(pruned, entry.Name())
	}
	if pruned == nil {
		pruned = []string{}
	}
	return pruned
}

// Run writes one snapshot. manual selects the on-demand filename.
// A second overlapping call returns already running and does not prune.
func Run(db *sql.DB, backupDir string, now time.Time, retentionDays int, manual bool) Result {
	if !runMu.TryLock() {
		return Result{Pruned: []string{}, Error: "already running"}
	}
	defer runMu.Unlock()
	return runLocked(db, backupDir, now, retentionDays, manual)
}

func runLocked(db *sql.DB, backupDir string, now time.Time, retentionDays int, manual bool) Result {
	fail := func(err error) Result {
		return Result{Pruned: []string{}, Error: err.Error()}
	}
	if db == nil {
		return fail(fmt.Errorf("database is not open"))
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return fail(err)
	}
	name := FileName(now)
	if manual {
		name = ManualFileName(now)
	}
	dest := filepath.Join(backupDir, name)
	temp := dest + ".tmp"
	_ = os.Remove(temp)
	query := `VACUUM INTO ` + quoteSQL(temp)
	if _, err := db.Exec(query); err != nil {
		_ = os.Remove(temp)
		return fail(err)
	}
	if err := os.Rename(temp, dest); err != nil {
		_ = os.Remove(temp)
		return fail(err)
	}
	pruned := []string{}
	if !manual {
		pruned = Prune(backupDir, retentionDays, now)
	}
	return Result{Success: true, Path: dest, Pruned: pruned}
}

func quoteSQL(path string) string {
	return "'" + strings.ReplaceAll(path, "'", "''") + "'"
}

// Hold blocks a second Run. Tests use it. The returned function releases it.
func Hold() func() {
	runMu.Lock()
	return runMu.Unlock
}
