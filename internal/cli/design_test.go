package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// TestDesignFolder keeps kalka's own project folder (design/, spec 14.1)
// clean: every document passes `kalka check` against the folder's domains
// with no problem and nothing left unchecked. It is the language used on
// kalka itself; a rule that fires here is a mistake in the plans or in the
// checker.
func TestDesignFolder(t *testing.T) {
	dir := filepath.Join("..", "..", "design")
	var out, errb bytes.Buffer
	code := Run([]string{"check", "--json", "--domain", dir, dir}, nil, &out, &errb)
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
	if len(r.Files) < 10 {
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
