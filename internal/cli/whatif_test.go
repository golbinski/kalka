package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/rules"
)

// kalka what-if on the sample of the drop box (docs/what-if.md).
func TestWhatIfCommand(t *testing.T) {
	file := filepath.Join("..", "..", "samples", "blueprints", "lending", "drop-box-returns.md")
	folder := filepath.Dir(file)
	code, out, errs := runCLI("what-if", file, "--domain", folder)
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	_, facts, _ := strings.Cut(out, "## Plan, trace 1\n")
	if want := `
### S1 · Close the loan when the box reads the barcode

- ` + "`ensures returned`" + `: the loan is closed. S2, S3 require it.
- ` + "`guards loans#I1`" + `: A copy is on at most one loan at a time

### S2 · Send the member with the first hold a notice

- ` + "`requires returned`" + `: the loan is closed. S1 ensures it.
- ` + "`ensures told`" + `: the member knows the copy is kept for them. S4 requires it.
- ` + "`changes notice`. Not in `guards`" + `: loans#I6, A member gets at most one notice a day about the same loan
- Serves G1, through B2: The member with the first hold on a title knows the same day that a copy is kept for them
- Ask **halfway** too.

### S3 · Mark the copy as due for the shelf

- ` + "`requires returned`" + `: the loan is closed. S1 ensures it.

### S4 · List for the desk who was told overnight

- ` + "`requires told`" + `: the member knows the copy is kept for them. S2 ensures it.

Not asked about: B1, B2, B3 (a step below realizes them).
`; facts != want {
		t.Errorf("facts:\n%s", facts)
	}
	for _, q := range check.Questions {
		if strings.Count(out, "- **"+q.Name+"**: "+q.Text) != 1 {
			t.Errorf("%s is not listed once", q.Name)
		}
	}

	code, out, _ = runCLI("what-if", file, "--domain", folder, "--json")
	var l check.WhatIfList
	if err := json.Unmarshal([]byte(out), &l); err != nil || code != exitOK || len(l.Questions) != 4 || len(l.Traces) != 1 {
		t.Fatalf("json %d %v %s", code, err, out)
	}
	s := l.Traces[0].Steps[1]
	if s.Step != "S2" || strings.Join(s.Ask, " ") != "missing unwanted mistimed halfway" || s.Changes[0].Unguarded[0].Ref != "loans#I6" || s.Serves[0].Through[0] != "B2" || l.Traces[0].LeftOut[0] != (check.LeftOut{Step: "B1", Reason: check.LeftRealized}) {
		t.Errorf("json: %+v", l.Traces[0])
	}

	if code, out, _ = runCLI("what-if", file, "--domain", folder, "--step", "B2"); code != exitOK || !strings.Contains(out, "### B2 · ") || strings.Contains(out, "### S1") {
		t.Errorf("--step: %d %s", code, out)
	}
	if code, _, errs = runCLI("what-if", file, "--step", "Z9"); code == exitOK || !strings.Contains(errs, "Z9") {
		t.Errorf("an unknown step: %d %s", code, errs)
	}
	if code, _, _ = runCLI("what-if"); code != exitUsage {
		t.Errorf("no file: %d", code)
	}
}

// The plan docs/writing-blueprints.md improves has no findings, before and after, and a
// comment on its step holds (Ask what if).
func TestWhatIfExample(t *testing.T) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "writing-blueprints.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(raw), "\n## Ask what if\n")
	section, _, _ = strings.Cut(section, "\n## Check before handing over\n")
	parts := strings.Split(section, "\n````")
	if len(parts) != 5 {
		t.Fatalf("%d parts", len(parts))
	}
	for i, block := range []string{parts[1], parts[3]} {
		file := filepath.Join(t.TempDir(), "plan.md")
		body := "# Tell the first member in the queue\n\n## Plan\n" + strings.TrimPrefix(block, "markdown")
		if err := os.WriteFile(file, []byte(body+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, _ := runCLI("check", "--json", file)
		var r struct {
			Files []struct {
				Diagnostics []bp.Problem `json:"diagnostics"`
				Traces      []struct {
					Divergences []bp.Divergence `json:"divergences"`
				} `json:"traces"`
			} `json:"files"`
		}
		err := json.Unmarshal([]byte(out), &r)
		// Of a file outside a team there is always the note that it is not published.
		problem := func(p bp.Problem) bool { return p.Rule != rules.NotPublished }
		if err != nil || code != exitOK || len(r.Files) != 1 || slices.ContainsFunc(r.Files[0].Diagnostics, problem) || len(r.Files[0].Traces) != 1 || len(r.Files[0].Traces[0].Divergences) != 0 {
			t.Errorf("example %d: exit %d %v\n%s", i+1, code, err, out)
		}
		doc, err := bp.Parse([]byte(body))
		if err != nil || !doc.HasAnchor("plan#C2") {
			t.Errorf("example %d has no plan#C2: %v", i+1, err)
		}
	}
}
