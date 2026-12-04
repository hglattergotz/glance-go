package api

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/backup"
)

// TestPortedScheduler carries the three db-backup scheduler cases.
// StartJobs arms the loops once per process. Cancelling the context stops
// them and does not clear that arm, so a later StartJobs stays a no-op.
func TestPortedScheduler(t *testing.T) {
	t.Run("arms a timer and reports itself active", func(t *testing.T) {
		app := openApp(t)
		if app.JobsStarted() != 0 {
			t.Fatal(app.JobsStarted())
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		app.StartJobs(ctx)
		if app.JobsStarted() != 1 {
			t.Fatal(app.JobsStarted())
		}
		cancel()
		if app.JobsStarted() != 1 {
			t.Fatal(app.JobsStarted())
		}
	})

	t.Run("does not fire before the scheduled hour", func(t *testing.T) {
		midnight := time.Date(2026, 8, 9, 0, 0, 0, 0, backup.Zone)
		if backup.MsUntilNextRun(midnight, backup.Hour) != 2*time.Hour {
			t.Fatal(backup.MsUntilNextRun(midnight, backup.Hour))
		}
		if backup.MsUntilNextRun(time.Now().In(backup.Zone), backup.Hour) < time.Second {
			t.Skip("the nightly hour is less than a second away")
		}
		app := openApp(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		app.StartJobs(ctx)
		time.Sleep(50 * time.Millisecond)
		matches, err := filepath.Glob(filepath.Join(filepath.Dir(app.DBPath), "backups", "glance_*.db"))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) != 0 {
			t.Fatal(matches)
		}
	})

	t.Run("ignores a second start while already scheduled", func(t *testing.T) {
		app := openApp(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		app.StartJobs(ctx)
		app.StartJobs(ctx)
		if app.JobsStarted() != 1 {
			t.Fatal(app.JobsStarted())
		}
	})
}
