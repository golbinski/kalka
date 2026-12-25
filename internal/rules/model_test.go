package rules

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// docs/core-model.md gives every rule its place: defined in the model, or
// outside it with the reason. A new rule needs a row there.
func TestCoreModelCoversEveryRule(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "core-model.md"))
	if err != nil {
		t.Fatal(err)
	}
	places := []string{"model", "lexical", "administrative", "reader-dependent"}
	rows := map[string]bool{}
	re := regexp.MustCompile("(?m)^\\| `([a-z-]+)` \\| `([A-Z]+[0-9]{2})` \\| (.+?) \\| (.+?) \\| (.+?) \\|$")
	for _, m := range re.FindAllStringSubmatch(strings.ReplaceAll(string(raw), "\r\n", "\n"), -1) {
		name, id, severity, place := m[1], m[2], m[3], m[4]
		r, ok := byName[name], Known(name)
		switch {
		case !ok:
			t.Errorf("the table lists %s, which is not a rule", name)
		case rows[name]:
			t.Errorf("the table lists %s twice", name)
		case severity != string(r.Severity) || id != r.ID:
			t.Errorf("%s: the table says %s, %s; the rule is %s, %s", name, id, severity, r.ID, r.Severity)
		case !slices.Contains(places, place):
			t.Errorf("%s: %q is no place", name, place)
		}
		rows[name] = true
	}
	for _, r := range All() {
		if !rows[r.Name] {
			t.Errorf("docs/core-model.md, section 7, has no row for %s (%s): define it in the model, or say why it is outside", r.Name, r.ID)
		}
	}
}
