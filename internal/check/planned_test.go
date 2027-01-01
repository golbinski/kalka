package check_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

const libDomain = "~~~glossary\nterm loan: A copy lent\n~~~\n\n~~~invariants\ninvariant L1: At most three loans at a time\n  why copies are few\ninvariant L2: A loan is renewed at most twice\n~~~"

// found are the findings of a rule on a file, as the text after the rule.
func found(t *testing.T, dir, file, rule string) string {
	t.Helper()
	f := docfolder.New(dir)
	var out []string
	for _, p := range check.Document(parseFile(t, filepath.Join(dir, file)), check.Options{Domains: f.Tree(), Docs: f}).Problems {
		if p.Rule == rule {
			out = append(out, fmt.Sprintf("%d %s: %s", p.Line, p.Node, p.Message))
		}
	}
	return strings.Join(out, "\n")
}

func planText(title, head, block string) string {
	return "---\nkalka_parent: lib\n" + head + "---\n# " + title + "\n\n~~~invariants\nfor lib\n" + block + "\n~~~\n"
}

// Two open plans that want different things of one item of a domain are both
// warned, each with what the other wants.
//
// kalka: kalka.language#one-text-can-hold
func TestTwoPlansAndOneItem(t *testing.T) {
	const only = ". Only one can hold: agree on one text, or archive one of the plans"
	term := func(title, def string) string {
		return strings.NewReplacer("~~~invariants", "~~~glossary").Replace(planText(title, "", "term Loan: "+def))
	}
	for name, c := range map[string]struct{ a, b, wantA, wantB string }{
		"changed and changed": {
			planText("A", "", "invariant L1: Two"), planText("B", "", "invariant L1: Ten."),
			`8 L1: "B" also changes lib#L1, to: Ten` + only, `8 L1: "A" also changes lib#L1, to: Two` + only,
		},
		"changed and retired": {
			planText("A", "", "invariant L1: Two"), planText("B", "", "retires L1"),
			`8 L1: "B" retires lib#L1, which this plan changes` + only, `8 L1: "A" changes lib#L1, which this plan retires, to: Two` + only,
		},
		"new and new": {
			planText("A", "", "invariant N1: Two"), planText("B", "", "invariant N1: Ten"),
			`8 N1: "B" also brings lib#N1, as: Ten` + only, `8 N1: "A" also brings lib#N1, as: Two` + only,
		},
		"a term": {
			term("A", "A book lent"), term("B", "A thing lent"),
			`8 Loan: "B" also changes lib#Loan, to: A thing lent` + only, `8 Loan: "A" also changes lib#Loan, to: A book lent` + only,
		},
		"the same text":         {planText("A", "", "invariant L1: Two"), planText("B", "", "invariant L1: Two\n  why it is fair"), "", ""},
		"both retire":           {planText("A", "", "retires L1"), planText("B", "", "retires L1"), "", ""},
		"different items":       {planText("A", "", "invariant L1: Two"), planText("B", "", "invariant L2: Ten"), "", ""},
		"one is implemented":    {planText("A", "", "invariant L1: Two"), planText("B", "kalka_implemented: 2026-12-01T10:00:00Z\n", "invariant L1: Ten"), "", ""},
		"one is archived":       {planText("A", "", "invariant L1: Two"), planText("B", "kalka_archived: 2026-12-01T10:00:00Z\n", "invariant L1: Ten"), "", ""},
		"the domain has it":     {planText("A", "", "invariant L1: Two"), planText("B", "", "invariant L1: At most three loans at a time\n  why copies are few"), "", ""},
		"one file, twice there": {planText("A", "", "invariant L1: Two"), planText("A", "", "invariant L1: Two"), "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir := proseFolder(t, map[string]string{"lib-domain.md": domainText("lib", "", libDomain), "a.md": c.a, "b.md": c.b})
			if got := found(t, dir, "a.md", "changed-by-two-plans"); got != c.wantA {
				t.Errorf("a: %s\nwant %s", got, c.wantA)
			}
			if got := found(t, dir, "b.md", "changed-by-two-plans"); got != c.wantB {
				t.Errorf("b: %s\nwant %s", got, c.wantB)
			}
		})
	}
}

// A plan and the plans above it are left to inherited-item-redefined; two
// plans below one epic are compared.
//
// kalka: kalka.language#one-text-can-hold
func TestPlanAndItsParentAreNotTwo(t *testing.T) {
	const top, mid = "8d1c0f2a-4b7e-4c39-9a51-000000000001", "8d1c0f2a-4b7e-4c39-9a51-000000000002"
	below := func(title, id, parent, text string) string {
		return strings.Replace(planText(title, id, "invariant L1: "+text), "kalka_parent: lib", "kalka_parent: "+parent, 1)
	}
	dir := proseFolder(t, map[string]string{
		"lib-domain.md": domainText("lib", "", libDomain),
		"epic.md":       planText("Epic", "kalka_id: "+top+"\n", "invariant L1: Two"),
		"mid.md":        below("Mid", "kalka_id: "+mid+"\n", top, "Four"),
		"low.md":        below("Low", "", mid, "Five"),
		"side.md":       below("Side", "", top, "Six"),
	})
	const only = ". Only one can hold: agree on one text, or archive one of the plans"
	for file, want := range map[string]string{
		"epic.md": "",
		"mid.md":  `9 L1: "Side" also changes lib#L1, to: Six` + only,
		"low.md":  `8 L1: "Side" also changes lib#L1, to: Six` + only,
		"side.md": `8 L1: "Low" also changes lib#L1, to: Five` + only + "\n" + `8 L1: "Mid" also changes lib#L1, to: Four` + only,
	} {
		if got := found(t, dir, file, "changed-by-two-plans"); got != want {
			t.Errorf("%s: %s\nwant %s", file, got, want)
		}
	}
	if found(t, dir, "mid.md", "inherited-item-redefined") == "" {
		t.Error("nothing about the plan above")
	}
}

// A rule that an open plan would change is said where it is read: on the
// domain, in the context of a plan that guards it, and as a note. Rules the
// plan does not guard stay as they are, and nobody is told of their own change.
//
// kalka: kalka.language#would-be-changed-is-said
func TestWouldBeChanged(t *testing.T) {
	guarding := "---\nkalka_parent: lib\n---\n# Lend\n\n~~~trace\nlane code\nstep C1: Lend\n  guards lib#L1\n  next C2\nstep C2: Gone\n  change removed\n  guards lib#L2\n~~~\n"
	dir := proseFolder(t, map[string]string{
		"lib-domain.md": domainText("lib", "", libDomain),
		"change.md":     planText("More loans", "", "invariant L1: Ten"),
		"lend.md":       guarding,
		"retire.md":     planText("No limits", "", "retires L1\nretires L2"),
	})
	f := docfolder.New(dir)
	rows := func(file string) map[string]check.WouldBe {
		doc := parseFile(t, filepath.Join(dir, file))
		s := check.NewStandings(f.Tree(), f)
		c := check.ContextOf(doc, check.Options{Domains: f.Tree(), Docs: f})
		r := check.Matrix(doc, c, f)
		s.AddStanding(r, doc, c, 0)
		out := map[string]check.WouldBe{}
		for _, x := range r {
			out[x.Ref] = x.WouldBe
		}
		return out
	}
	said := func(b check.WouldBe) string {
		var out []string
		for _, p := range b.Changed {
			out = append(out, "changed by "+p.Title+": "+p.Text)
		}
		for _, p := range b.Retired {
			out = append(out, "retired by "+p.Title)
		}
		return strings.Join(out, "; ")
	}
	for _, c := range []struct{ file, ref, want string }{
		{"lib-domain.md", "L1", "changed by More loans: Ten; retired by No limits"},
		{"lib-domain.md", "L2", "retired by No limits"},
		{"lend.md", "lib#L1", "changed by More loans: Ten; retired by No limits"},
	} {
		if got := said(rows(c.file)[c.ref]); got != c.want {
			t.Errorf("%s %s: %q", c.file, c.ref, got)
		}
	}
	md := contextIn(t, dir, "lend.md", false).Markdown()
	for _, s := range []string{
		"- lib#L1: At most three loans at a time (C1 guards it; \"More loans\" would change it to: Ten; \"No limits\" would retire it)\n",
		"- lib#L2: A loan is renewed at most twice (guarded by C2, which the plan removes)\n",
	} {
		if !strings.Contains(md, s) {
			t.Errorf("the context lacks %q:\n%s", s, md)
		}
	}
	want := "8 C1: step C1: guards lib#L1, which \"More loans\" would change to: Ten\n8 C1: step C1: guards lib#L1, which \"No limits\" would retire"
	if got := found(t, dir, "lend.md", "guards-changing-rule"); got != want {
		t.Errorf("notes: %s", got)
	}
	if got := found(t, dir, "change.md", "guards-changing-rule"); got != "" {
		t.Errorf("told of its own change: %s", got)
	}
}
