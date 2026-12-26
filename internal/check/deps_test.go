package check_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The checker takes documents and gives findings: it knows neither how files
// are stored nor how plugins run. What reads folders is docfolder.
func TestCheckerStandsAlone(t *testing.T) {
	const module = "github.com/golbinski/kalka/internal/"
	banned := []string{module + "store", module + "plugin", module + "fsutil", module + "core", "os/exec"}
	for _, pkg := range []string{"check", "blueprint"} {
		out, err := exec.Command("go", "list", "-deps", module+pkg).Output()
		if err != nil {
			t.Fatal(err)
		}
		deps := strings.Fields(string(out))
		if !slices.Contains(deps, module+pkg) {
			t.Fatalf("go list says nothing of %s: %s", pkg, out)
		}
		for _, b := range banned {
			if slices.Contains(deps, b) {
				t.Errorf("internal/%s depends on %s, directly or not", pkg, b)
			}
		}
	}
}
