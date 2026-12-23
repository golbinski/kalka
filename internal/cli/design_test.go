package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// TestDesignFolder keeps kalka's own project folder (design/, spec 14.1)
// clean: every document passes `kalka check` against the folder's domains
// with no problem and nothing left unchecked. It is the language used on
// kalka itself; a rule that fires here is a mistake in the plans or in the
// checker.
func TestDesignFolder(t *testing.T) {
	dir := filepath.Join("..", "..", "design")
	cleanCheck(t, 10, "--domain", dir, dir)
}

// TestDomainStart keeps the domain the app offers a team that has none yet
// in the language of today.
func TestDomainStart(t *testing.T) {
	file := filepath.Join("..", "..", "web", "src", "domain-start.md")
	cleanCheck(t, 1, "--domain", file, file)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := bp.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.IsDomain() || len(doc.Glossary()) == 0 || len(doc.Invariants()) == 0 {
		t.Fatal("the start is not a domain with a term and a rule")
	}
}

// cleanCheck runs `kalka check` and fails on any problem, or when it read
// fewer than atLeast documents.
func cleanCheck(t *testing.T, atLeast int, args ...string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(append([]string{"check", "--json"}, args...), nil, &out, &errb)
	var r struct {
		Summary map[string]int `json:"summary"`
		Files   []struct {
			File        string `json:"file"`
			Diagnostics []struct {
				Rule, Severity, Message string
				Line                    int
			} `json:"diagnostics"`
		} `json:"files"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%v: %s%s", err, out.String(), errb.String())
	}
	if len(r.Files) < atLeast {
		t.Fatalf("only %d documents read", len(r.Files))
	}
	for _, f := range r.Files {
		for _, d := range f.Diagnostics {
			if d.Severity != "note" {
				t.Errorf("%s:%d: %s [%s] %s", f.File, d.Line, d.Severity, d.Rule, d.Message)
			}
		}
	}
	if code != 0 {
		t.Errorf("exit %d, summary %v", code, r.Summary)
	}
}

// ruleMark names the rules of kalka's own domains (design/domains) that a
// test checks: a comment line "kalka: <domain>#<id>, ..." just above it.
var (
	ruleMark  = regexp.MustCompile(`^\s*// kalka: (.+)$`)
	testStart = regexp.MustCompile(`^\s*(func (Test|Fuzz)|(it|test|describe)\()`)
)

// TestRulesNamedByTests: every rule a test names is in kalka's own domains,
// so a renamed or removed rule fails here. The rules that no test names are
// logged (go test -v); being named says nothing of how good the test is.
func TestRulesNamedByTests(t *testing.T) {
	root := filepath.Join("..", "..")
	named := map[string][]string{}
	docs, _ := filepath.Glob(filepath.Join(root, "design", "domains", "*.md"))
	for _, f := range docs {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := bp.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range doc.Invariants() {
			named[doc.DomainName()+"#"+v.ID] = nil
		}
	}
	if len(named) < 20 {
		t.Fatalf("only %d rules read", len(named))
	}
	for _, dir := range []string{"cmd", "internal", filepath.Join("web", "src")} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(p, "_test.go") && !strings.HasSuffix(p, ".test.ts") && !strings.HasSuffix(p, ".test.tsx") {
				return err
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			lines := strings.Split(string(raw), "\n")
			for i, l := range lines {
				m := ruleMark.FindStringSubmatch(l)
				if m == nil {
					continue
				}
				at := fmt.Sprintf("%s:%d", p, i+1)
				if i+1 == len(lines) || !testStart.MatchString(lines[i+1]) {
					t.Errorf("%s: a rule is named, but no test starts on the next line", at)
				}
				for _, r := range strings.Split(m[1], ", ") {
					if _, ok := named[r]; !ok {
						t.Errorf("%s: no rule %s in design/domains", at, r)
						continue
					}
					named[r] = append(named[r], at)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range slices.Sorted(maps.Keys(named)) {
		if len(named[r]) == 0 {
			t.Logf("no test names %s", r)
		}
	}
}
