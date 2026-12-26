package check_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

func whatIf(t *testing.T, body, step string) check.WhatIfList {
	t.Helper()
	l, err := check.WhatIf(parsed(t, "", body), check.Options{}, step)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// asked is the steps asked about with the questions, "C1 missing …".
func asked(w check.WhatIfTrace) string {
	var out []string
	for _, s := range w.Steps {
		out = append(out, s.Step+" "+strings.Join(s.Ask, " "))
	}
	return strings.Join(out, "; ")
}

func left(w check.WhatIfTrace) string {
	var out []string
	for _, s := range w.LeftOut {
		out = append(out, s.Step+" "+s.Reason)
	}
	return strings.Join(out, "; ")
}

func wantIn(t *testing.T, text string, lines ...string) {
	t.Helper()
	for _, l := range lines {
		if !strings.Contains(text, l+"\n") {
			t.Errorf("no line %q in:\n%s", l, text)
		}
	}
}

// Which steps are asked about (docs/what-if.md 2).
func TestWhatIfSteps(t *testing.T) {
	const three = "missing unwanted mistimed"
	for _, c := range []struct{ name, body, asked, left string }{
		{"one lane, no change", steps("step C1: Close the loan\n  next C2\nstep C2: Print a receipt\n"), "C1 " + three + "; C2 " + three, ""},
		{"three lanes", fenced("trace", "lane business\nstep B1: A copy comes back\nlane service\nstep S1: Close the loan\n  realizes B1\nstep S2: Count the returns\nlane code\nstep C1: Write the row\n  realizes S1\n"),
			"S2 " + three + "; C1 " + three, "B1 realized-below; S1 realized-below"},
		{"changes only", steps("step C1: Close the loan\n  next C2\nstep C2: Print a receipt\n  next C3\n  change modified\nstep C3: Shelve the copy\n  change new\n"),
			"C2 " + three + "; C3 " + three, "C1 unchanged"},
		{"a removed step", steps("step C1: Close the loan\n  next C2\nstep C2: Print a receipt\n  next C3\n  change removed\nstep C3: Shelve the copy\n  change new\n"),
			"C3 " + three, "C1 unchanged"},
		{"realized by a removed step only", fenced("trace", "lane business\nstep B1: A copy comes back\n  change modified\nlane code\nstep C1: Close the loan\n  realizes B1\n  change removed\n"),
			"B1 " + three, ""},
		{"halfway from two effects", steps("step C1: Close the loan\n  next C2\n  ensures closed: the loan is closed\nstep C2: Free the copy\n  next C3\n  ensures free: the copy can be lent\n  ends closed\nstep C3: Tell the desk\n  changes copy\n  ends free\n"),
			"C1 " + three + "; C2 " + three + " halfway; C3 " + three + " halfway", ""},
	} {
		w := whatIf(t, c.body, "").Traces[0]
		if asked(w) != c.asked || left(w) != c.left {
			t.Errorf("%s: asked %q, left out %q", c.name, asked(w), left(w))
		}
	}
}

// What is said about conditions: along routes, in the same lane, with
// removed steps passed through and never named.
func TestWhatIfConditions(t *testing.T) {
	text := whatIf(t, fenced("trace", `lane business
step B1: A copy comes back
  ensures returned: the loan is closed
lane code
step C1: Read the barcode
  next C2
  requires open: the desk is open
  change new
step C2: Close the loan
  next C3
  requires told
  ensures returned
  change new
step C3: Record it on paper
  next C4
  change removed
  requires returned
step C4: Tell the next member
  back C2: while copies remain
  requires returned
  ensures told: the member knows
  ends returned
  change new
`), "").Markdown()
	wantIn(t, text,
		"- `requires open`: the desk is open. The lane assumes it.",
		"- `requires told`: the member knows. C4 ensures it.",
		"- `ensures returned`: the loan is closed. C4 requires it.",
		"- `requires returned`: the loan is closed. C2 ensures it.",
		"- `ends returned`: the loan is closed. No later step requires it while it is ended.", // C2 ensures it again on the way round
		"- `ensures told`: the member knows. C2 requires it.")
}

func TestWhatIfNoStepBefore(t *testing.T) {
	text := whatIf(t, steps("step C1: Tell the member\n  next C2\n  requires returned\nstep C2: Close the loan.\n  ensures returned\n  ensures told: The member knows.\n"), "").Markdown()
	wantIn(t, text,
		"- `requires returned`. No earlier step ensures it.",
		"- `ensures returned`. No later step requires it.",
		"- `ensures told`: The member knows. No later step requires it.",
		"- Ask **halfway** too.")
}

func TestWhatIfGoals(t *testing.T) {
	body := fenced("goals", "goal G1: The copy is back\ngoal G2: The member knows\n") + fenced("trace", `lane business
step B1: A copy comes back
  realizes G1
step B2: The member is told
  realizes G1
  realizes G2
lane service
step S1: Handle the return
  realizes B1
  realizes B2
lane code
step C1: Close the loan and tell the member
  realizes S1
`)
	wantIn(t, whatIf(t, body, "").Markdown(), "- Serves G1, through B1, B2: The copy is back", "- Serves G2, through B2: The member knows", "Not asked about: B1, B2, S1 (a step below realizes them).")
	wantIn(t, whatIf(t, body, "B1").Markdown(), "- Serves G1: The copy is back")
}

// Blocks that give nothing to ask, each in one line.
func TestWhatIfNothing(t *testing.T) {
	broken := steps("step C1: Close the loan\n  next C9\n")
	fine := steps("step D1: Shelve the copy\n")
	for _, c := range []struct{ name, body, want string }{
		{"no trace", "Prose alone.\n", "# What if: Loans\n\nThere is no trace, so there is nothing to ask about.\n"},
		{"errors", broken, "# What if: Loans\n\n## Plan, trace 1\n\nSkipped: the block has errors. Run `kalka check`.\n"},
		{"all removed", steps("step C1: Close the loan\n  change removed\n"), "# What if: Loans\n\n## Plan, trace 1\n\nNothing to ask about. The plan removes every step.\n"},
		{"only a removal", steps("step C1: Close the loan\n  next C2\nstep C2: Print\n  change removed\n"), "# What if: Loans\n\n## Plan, trace 1\n\nNothing to ask about. Not asked about: C1 (the plan does not change it).\n"},
	} {
		if got := whatIf(t, c.body, "").Markdown(); got != c.want {
			t.Errorf("%s:\n%s", c.name, got)
		}
	}
	both := whatIf(t, broken+fine, "")
	if len(both.Traces) != 2 || !both.Traces[0].Errors || asked(both.Traces[1]) == "" {
		t.Errorf("a broken block hides the other: %+v", both.Traces)
	}
}

// --step asks about one step whatever the rule says.
func TestWhatIfStep(t *testing.T) {
	body := steps("step C1: Close the loan\n  next C2\nstep C2: Print a receipt\n  next C3\n  change removed\nstep C3: Shelve the copy\n  change new\n") + steps("step D1: Shelve the copy\n")
	for _, id := range []string{"C1", "C2", "D1"} {
		l := whatIf(t, body, id)
		if len(l.Traces) != 1 || len(l.Traces[0].Steps) != 1 || l.Traces[0].Steps[0].Step != id || len(l.Traces[0].LeftOut) != 0 {
			t.Errorf("--step %s: %+v", id, l.Traces)
		}
	}
	if _, err := check.WhatIf(parsed(t, "", body), check.Options{}, "C9"); err == nil || !strings.Contains(err.Error(), "no trace of the document has a step C9; it has C1, C2, C3, D1") {
		t.Errorf("an unknown step: %v", err)
	}
}

// With a domain version not here, what depends on it is said to be missing
// and the rest is printed.
func TestWhatIfNotHere(t *testing.T) {
	doc := parsed(t, "kalka_parent: lending/loans@v9\n", fenced("goals", "goal G1: The copy is back\n")+steps("step C1: Close the loan\n  realizes G1\n  changes loan\n  guards loans#I1\n"))
	l, err := check.WhatIf(doc, check.Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, l.Markdown(),
		"- Not here: domain version lending/loans@v9.",
		"- Invariants that mention what a step `changes`: not looked for.",
		"- `changes loan`",
		"- `guards loans#I1`: not here",
		"- Serves G1: The copy is back")
}

// On every document of the repository: the invariants under changes are
// those of unguarded-change, the list is the same on every run, and it stays
// short enough to go through.
func TestWhatIfOnSamples(t *testing.T) {
	changes := 0
	for _, root := range []string{"../../samples/blueprints", "../../design"} {
		f := docfolder.New(root)
		o := check.Options{Domains: f.Tree(), Docs: f}
		err := filepath.WalkDir(root, func(path string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || filepath.Ext(path) != ".md" {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			doc, err := bp.Parse(raw)
			if err != nil {
				return err
			}
			l, err := check.WhatIf(doc, o, "")
			if err != nil {
				return err
			}
			if again, _ := check.WhatIf(doc, o, ""); again.Markdown() != l.Markdown() {
				t.Errorf("%s: not the same twice", path)
			}
			divs := check.Divergences(doc, o)
			for i, w := range l.Traces {
				questions := 0
				for _, s := range w.Steps {
					questions += len(s.Ask)
					var got, want []string
					for _, c := range s.Changes {
						for _, v := range c.Unguarded {
							if x := v.Ref + ": " + v.Statement; !slices.Contains(got, x) {
								got = append(got, x)
							}
						}
					}
					for _, d := range divs[i] {
						if d.Class == bp.DivUnguardedChange && d.Node == s.Step {
							want = append(want, d.Names[0]+": "+d.Statement)
						}
					}
					changes += len(want)
					slices.Sort(got)
					slices.Sort(want)
					if !slices.Equal(got, want) {
						t.Errorf("%s, step %s: %v, unguarded-change has %v", path, s.Step, got, want)
					}
				}
				if len(w.Steps) > 6 || questions > 18 {
					t.Errorf("%s, trace %d: %d steps, %d questions", path, w.Trace, len(w.Steps), questions)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if changes == 0 {
		t.Error("no sample has an unguarded-change")
	}
}

// The two pages write the questions as the program does.
func TestWhatIfWords(t *testing.T) {
	for _, file := range []string{"../../docs/writing-blueprints.md", "../../docs/what-if.md"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range check.Questions {
			if row := fmt.Sprintf("| `%s` | %s |", q.Name, q.Text); strings.Count(string(raw), row) != 1 {
				t.Errorf("%s does not have the row %s once", file, row)
			}
		}
	}
}

// Of a condition a step ends, only the steps that find it ended are named.
func TestWhatIfEnds(t *testing.T) {
	trace := func(c2, more string) string {
		return "# Reminders\n\n## Plan\n\n```trace\nlane code\n\nstep C1: Send the reminder\n  ensures sent: a reminder is on its way\n  next C2\n" +
			"step C2: Wait a day\n  requires sent\n  ends sent\n" + c2 + more + "```\n"
	}
	call := "step C3: Call the member\n  requires sent\n"
	for name, c := range map[string]struct{ text, want string }{
		"ensured again before it comes round":  {trace("  back C1: not read yet\n", ""), ""},
		"a later step":                         {trace("  next C3\n", call), "C3"},
		"both":                                 {trace("  next C3: read\n  back C1: not read yet\n", call), "C3"},
		"a loop past the step that ensures it": {trace("  back C2: not read yet\n", ""), "C2"},
		"ensured by a step that needs it":      {trace("  next C3\n", "step C3: Send another\n  requires sent\n  ensures sent\n  next C4\nstep C4: Close it\n  requires sent\n"), "C3"},
		"ensured by a step the plan removes":   {trace("  next C3\n", "step C3: Send another\n  ensures sent\n  change removed\n  next C4\nstep C4: Close it\n  requires sent\n"), "C4"},
	} {
		d, err := bp.Parse([]byte(c.text))
		if err != nil {
			t.Fatal(err)
		}
		l, err := check.WhatIf(d, check.Options{}, "C2")
		if err != nil || len(l.Traces) != 1 || len(l.Traces[0].Steps) != 1 {
			t.Fatalf("%s: %v %+v", name, err, l)
		}
		if got := strings.Join(l.Traces[0].Steps[0].Ends[0].RequiredBy, " "); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		if none := "`ends sent`: a reminder is on its way. No later step requires it while it is ended."; strings.Contains(l.Markdown(), none) != (c.want == "") {
			t.Errorf("%s:\n%s", name, l.Markdown())
		}
	}
}
