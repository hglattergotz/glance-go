package appdb

import (
	"path/filepath"
	"testing"
)

func TestDBPath(t *testing.T) {
	tests := []struct {
		dataDir  string
		override string
		want     string
	}{
		{dataDir: "/data", override: "", want: filepath.Join("/data", "glance.db")},
		{dataDir: "/data", override: "   ", want: filepath.Join("/data", "glance.db")},
		{dataDir: "/data", override: "/var/lib/glance.db", want: "/var/lib/glance.db"},
		{dataDir: "/data", override: "  /tmp/x.db  ", want: "  /tmp/x.db  "},
	}
	for _, tc := range tests {
		if got := DBPath(tc.dataDir, tc.override); got != tc.want {
			t.Errorf("DBPath(%q, %q) = %q, want %q", tc.dataDir, tc.override, got, tc.want)
		}
	}
}
