package weather

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheKeyIncludesUnits(t *testing.T) {
	if LocationKey(40.7128, -74.006, "imperial") != "40.71,-74.01,imperial" {
		t.Fatal(LocationKey(40.7128, -74.006, "imperial"))
	}
	dir := t.TempDir()
	path := CachePath(dir)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	imperial := Normalized{Units: "imperial", FetchedAt: now.Format(time.RFC3339), Alerts: []any{}}
	metric := Normalized{Units: "metric", FetchedAt: now.Format(time.RFC3339), Alerts: []any{}}
	SetCached(path, 40.7128, -74.006, "imperial", imperial, time.Hour, now)
	SetCached(path, 40.7128, -74.006, "metric", metric, time.Hour, now)
	old := readCache(path)
	old.Entries["40.71,-74.01"] = cacheEntry{LocationKey: "40.71,-74.01", ExpiresAt: now.Add(time.Hour).Format(time.RFC3339), Data: Normalized{Units: "old"}}
	writeCache(path, old)

	got, ok := GetCached(path, 40.7128, -74.006, "imperial", now)
	if !ok || got.Units != "imperial" {
		t.Fatalf("imperial %+v %v", got, ok)
	}
	got, ok = GetCached(path, 40.7128, -74.006, "metric", now)
	if !ok || got.Units != "metric" {
		t.Fatalf("metric %+v %v", got, ok)
	}
	if _, ok := GetCached(path, 40.7128, -74.006, "imperial", now.Add(2*time.Hour)); ok {
		t.Fatal("expired entry was returned")
	}
	ClearLocation(path, 40.7128, -74.006)
	file := readCache(path)
	if len(file.Entries) != 0 {
		t.Fatalf("cleared entries %+v", file.Entries)
	}
	if _, err := os.Stat(filepath.Join(dir, "weather", "cache.json")); err != nil {
		t.Fatal(err)
	}
}

func TestUVAndWind(t *testing.T) {
	if UVDescription(0) != "Low" || UVDescription(3) != "Moderate" || UVDescription(6) != "High" || UVDescription(8) != "Very High" || UVDescription(11) != "Extreme" {
		t.Fatal("uv labels")
	}
	if WindArrow("NE") != "↙" || WindArrow("nope") != "→" {
		t.Fatal("wind")
	}
	if Emoji("CLEAR", false) != "🌙" || Emoji("NOPE", true) != "🌤️" {
		t.Fatal("emoji")
	}
}
