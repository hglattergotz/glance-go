package web

import (
	"os"
	"os/exec"
	"testing"
)

// TestPortedUIModules runs the Node tests that exercise the real composables:
// useEnvironment, the ENVIRONMENTS checks from SettingsPanel, and useListReorder,
// plus the calendar view helpers.
func TestPortedUIModules(t *testing.T) {
	if _, err := os.Stat("ui/node_modules/vue"); err != nil {
		t.Fatalf("web/ui dependencies are missing; run npm ci in web/ui: %v", err)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--experimental-strip-types", "--test",
		"ported/useEnvironment.test.ts",
		"ported/settingsPanel.test.ts",
		"ported/useListReorder.test.ts",
		"ported/calendarView.test.ts",
	)
	cmd.Dir = "ui"
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
