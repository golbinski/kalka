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
	re := regexp.MustCompile("(?m)^\\| `([A-Z][0-9]{3})` \\| (.+?) \\| (.+?) \\| (.+?) \\| (.+?) \\|$")
	for _, m := range re.FindAllStringSubmatch(strings.ReplaceAll(string(raw), "\r\n", "\n"), -1) {
		id, severity, title, place := m[1], m[2], m[3], m[4]
		r, ok := Lookup(id)
		switch {
		case !ok:
			t.Errorf("the table lists %s, which is not a rule", id)
		case rows[id]:
			t.Errorf("the table lists %s twice", id)
		case severity != string(r.Severity) || title != r.Title:
			t.Errorf("%s: the table says %s, %q; the rule is %s, %q", id, severity, title, r.Severity, r.Title)
		case !slices.Contains(places, place):
			t.Errorf("%s: %q is no place", id, place)
		}
		rows[id] = true
	}
	for _, r := range All() {
		if !rows[r.ID] {
			t.Errorf("docs/core-model.md, section 7, has no row for %s (%s): define it in the model, or say why it is outside", r.ID, r.Title)
		}
	}
}
