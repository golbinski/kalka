package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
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
