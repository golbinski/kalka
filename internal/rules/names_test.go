package rules_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

var root = filepath.Join("..", "..")

// A name says one thing: no rule is called as a class of divergence or an
// error kind is.
func TestNamesAreUnique(t *testing.T) {
	taken := map[string]string{}
	for _, c := range bp.Classes {
		taken[c.Name] = "a class of divergence"
	}
	raw, err := os.ReadFile(filepath.Join(root, "docs", "errors.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, kinds, _ := strings.Cut(string(raw), "<!-- error-kinds -->")
	kinds, _, ok := strings.Cut(kinds, "<!-- /error-kinds -->")
	if !ok {
		t.Fatal("docs/errors.md has no list of error kinds")
	}
	for _, l := range strings.Split(kinds, "\n") {
		cell, _, _ := strings.Cut(strings.TrimPrefix(l, "|"), "|")
		for _, m := range regexp.MustCompile("`([a-z-]+)`").FindAllStringSubmatch(cell, -1) {
			if taken[m[1]] != "" {
				t.Errorf("%s is %s and an error kind", m[1], taken[m[1]])
			}
			taken[m[1]] = "an error kind"
		}
	}
	if len(taken) < len(bp.Classes)+20 {
		t.Fatalf("%d names read", len(taken))
	}
	for _, r := range rules.All() {
		if taken[r.Name] != "" {
			t.Errorf("%s is a rule and %s", r.Name, taken[r.Name])
		}
	}
}

// A rule is called by its name and its id: no letter with three digits is
// left, and every id written beside a name is that rule's.
func TestRulesAreCalledByName(t *testing.T) {
	letter := regexp.MustCompile(`\b[FBSTGIPDAR]0[0-9]{2}\b`)
	pair := regexp.MustCompile("`?([a-z]+(?:-[a-z]+)+)`?(?: \\(|, | \\| `?)((?:SYNTAX|MODEL|DOC)[0-9]{2})\\b")
	id := regexp.MustCompile(`\b(?:SYNTAX|MODEL|DOC)[0-9]{2}\b`)
	pairs := 0
	for _, dir := range []string{"cmd", "design", "docs", "formal", "internal", "samples", "testdata", "tools", "web/src", "README.md", "specification.md"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "dist") {
				return filepath.SkipDir
			}
			switch filepath.Ext(p) {
			case ".go", ".md", ".json", ".ts", ".tsx", ".als", ".css":
			default:
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for i, l := range strings.Split(string(raw), "\n") {
				if m := letter.FindString(l); m != "" {
					t.Errorf("%s:%d: %s is no id", p, i+1, m)
				}
				for _, m := range pair.FindAllStringSubmatch(l, -1) {
					pairs++
					if r, ok := rules.Lookup(m[1]); !ok || r.ID != m[2] {
						t.Errorf("%s:%d: %s is not %s", p, i+1, m[1], m[2])
					}
				}
				if filepath.Ext(p) != ".md" {
					continue
				}
				for _, m := range id.FindAllString(pair.ReplaceAllString(l, ""), -1) {
					t.Errorf("%s:%d: %s stands without its name", p, i+1, m)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if pairs < 300 {
		t.Errorf("%d names with their ids read", pairs)
	}
}
