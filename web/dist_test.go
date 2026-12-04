package web

import (
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedScreens(t *testing.T) {
	index := mustRead(t, "dist/index.html")
	manage := mustRead(t, "dist/manage/index.html")
	if strings.Contains(index, "placeholder") || strings.Contains(manage, "placeholder") {
		t.Fatal("placeholder page is still embedded")
	}
	if !strings.Contains(index, "<title>Glance</title>") || !strings.Contains(index, `id="app"`) || !strings.Contains(index, "/assets/") {
		t.Fatalf("display html: %s", index)
	}
	if !strings.Contains(manage, "<title>Glance Management</title>") || !strings.Contains(manage, `id="app"`) {
		t.Fatalf("manage html: %s", manage)
	}

	var js strings.Builder
	err := fs.WalkDir(Dist, "dist", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".js") {
			return nil
		}
		body, err := fs.ReadFile(Dist, path)
		if err != nil {
			return err
		}
		js.Write(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	all := js.String()
	for _, needle := range []string{
		"No module assigned",
		"Module Not Found",
		"Settings saved successfully",
		"start-week-on-sunday",
		"twelve-hour",
		"Started auto-refresh",
	} {
		if !strings.Contains(all, needle) {
			t.Fatalf("embedded javascript missing %q", needle)
		}
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	body, err := fs.ReadFile(Dist, name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
