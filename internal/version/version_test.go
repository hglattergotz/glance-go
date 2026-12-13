package version

import "testing"

func TestString(t *testing.T) {
	origV, origC := Version, Commit
	t.Cleanup(func() {
		Version = origV
		Commit = origC
	})

	tests := []struct {
		version string
		commit  string
		want    string
	}{
		{version: "dev", commit: "", want: "dev"},
		{version: "1.4.0", commit: "abc123", want: "1.4.0 (abc123)"},
		{version: "1.4.0", commit: "0123456789abcdef0123456789abcdef01234567", want: "1.4.0 (0123456789abcdef0123456789abcdef01234567)"},
	}
	for _, tc := range tests {
		Version = tc.version
		Commit = tc.commit
		if got := String(); got != tc.want {
			t.Errorf("String(%q, %q) = %q, want %q", tc.version, tc.commit, got, tc.want)
		}
	}
}
