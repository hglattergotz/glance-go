package api

import (
	"context"
	"path/filepath"
	"time"

	"github.com/hglattergotz/glance-go/internal/backup"
	"github.com/hglattergotz/glance-go/internal/geocode"
)

// StartJobs starts the nightly backup and the geocode retry. A second call is ignored.
func (a *App) StartJobs(ctx context.Context) {
	if a == nil || a.DB == nil {
		return
	}
	a.jobsOnce.Do(func() {
		a.jobsStarted.Add(1)
		go a.backupLoop(ctx)
		go a.geocodeLoop(ctx)
	})
}

// JobsStarted reports how many times the schedulers were armed. It stays at 1
// after a second StartJobs call.
func (a *App) JobsStarted() int {
	if a == nil {
		return 0
	}
	return int(a.jobsStarted.Load())
}

func (a *App) backupLoop(ctx context.Context) {
	for {
		delay := backup.MsUntilNextRun(time.Now().In(backup.Zone), backup.Hour)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			dir := filepath.Join(filepath.Dir(a.DBPath), "backups")
			_ = backup.Run(a.DB, dir, time.Now().In(backup.Zone), backup.RetentionDays, false)
		}
	}
}

func (a *App) geocodeLoop(ctx context.Context) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			a.geocodeOnce(ctx)
			timer.Reset(time.Hour)
		}
	}
}

func (a *App) geocodeOnce(ctx context.Context) {
	key, _ := a.Config.Get().Get("google").Get("apiKey").String()
	geocode.Retry(ctx, a.DB, key, a.HTTP, 50, 200*time.Millisecond)
}
