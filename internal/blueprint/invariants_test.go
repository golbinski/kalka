package blueprint

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const lendingTrace = "```trace\nlane business\nstep B1: A member renews a loan\n  guards I1\n\n" +
	"lane code\nstep C1: renew() counts the renewals\n  realizes B1\n  guards loans#I3\n```\n"

func TestInvariantBlocks(t *testing.T) {
	inv := func(body string) string { return "```invariants\n" + body + "```\n" }
	for _, c := range []struct {
		name, body string
		n          int
		rules      string
	}{
		{"guarded", inv("invariant I1: A loan is renewed at most twice\n") + "\n" + lendingTrace, 1, ""},
		{"unguarded", inv("invariant I1: a\ninvariant I2: b\n") + "\n" + lendingTrace, 2, "invariant-unguarded"},
		{"no trace, no invariant-unguarded", inv("invariant I1: a\n"), 1, ""},
		{"retired needs nothing", inv("for loans\ninvariant I1: a\nretires I2\n") + "\n" + lendingTrace, 1, ""},
		{"guard on nothing", inv("invariant I2: a\n") + "\n" + lendingTrace, 1, "unknown-invariant invariant-unguarded"},
		{"id twice across blocks", inv("invariant I1: a\n") + "\n" + inv("invariant I1: b\n"), 1, ""},
		{"another document's invariant, guarded, needs no line", lendingTrace, 0, "unknown-invariant"},
		{"clash with a trace step", inv("invariant B1: a\n") + "\n" + strings.Replace(lendingTrace, "guards I1", "guards B1", 1), 1, ""},
	} {
		d, err := Parse([]byte("# Renewals\n\n## Plan\n\n" + c.body))
		if err != nil {
			t.Fatal(err)
		}
		if got := rulesOf(d, "invariant for"); got != c.rules || len(d.Invariants()) != c.n {
			t.Errorf("%s: rules %q, %d invariants; want %q, %d", c.name, got, len(d.Invariants()), c.rules, c.n)
			for _, p := range d.Problems() {
				t.Log(p.Rule, p.Message)
			}
		}
	}
	// The lexical rules of the language report the rest.
	for _, c := range []struct{ name, body, rules string }{
		{"bad id", inv("invariant 1 a: a\n"), "name-invalid"},
		{"no statement", inv("invariant I1:\n"), "header-incomplete"},
		{"status is no keyword", inv("invariant I1: a\n  status new\n"), "unknown-keyword"},
		{"for twice", inv("for library\ninvariant I1: a\nfor library.loans\n"), "for-misplaced"},
		{"bad changed name", inv("for library\ninvariant library#: a\n"), "name-invalid"},
		{"yaml key", inv("invariant I1: a\n  verified_by x\n"), "unknown-keyword"},
		{"colon", inv("invariant I1: a\n  why: x\n"), "colon-after-keyword"},
		{"affects is no keyword", inv("invariant I1: a\naffects library#L1\n"), "unknown-keyword"},
		{"verified-by is no keyword", inv("invariant I1: a\n  verified-by x\n"), "unknown-keyword"},
		{"refines is no keyword", inv("invariant I1: a\n  refines loan\n"), "unknown-keyword"},
	} {
		d, _ := Parse([]byte("# Renewals\n\n## Plan\n\n" + c.body))
		if got := rulesOf(d, "block for"); got != c.rules {
			t.Errorf("%s: rules %q, want %q", c.name, got, c.rules)
		}
	}
	// The parts of an invariant.
	d, _ := Parse([]byte("# R\n\n## Plan\n\n" + inv("invariant R2: A loan cannot be renewed: ever\n  why the queue waits\n")))
	if v := d.Invariants()[0]; v.ID != "R2" || v.Statement != "A loan cannot be renewed: ever" || v.Why != "the queue waits" || v.For != "" || v.Section != "plan" {
		t.Errorf("invariant %+v", v)
	}
}

// A for block says what the plan does to a domain node: its items are
// named plainly, and the node decides between new and changed (check
// labels them, for-item-effect); retires names an item; outside a for block,
// retires is retires-without-for.
func TestForBlocks(t *testing.T) {
	inv := func(s string) string { return "```invariants\n" + s + "```\n" }
	d, _ := Parse([]byte("# R\n\n## Plan\n\n" + inv("for library.loans\n\ninvariant N1: Online and desk renewals give the same due date\ninvariant L3: A loan is renewed at most three times\nretires L5\n")))
	if got := rulesOf(d, "block for") + rulesOf(d, "invariant for"); got != "" {
		t.Errorf("rules %q", got)
		for _, p := range d.Problems() {
			t.Log(p.Rule, p.Message)
		}
	}
	vs := d.Invariants()
	if len(vs) != 2 || vs[0].For != "library.loans" || vs[1].ID != "L3" || vs[1].For != "library.loans" {
		t.Fatalf("invariants %+v", vs)
	}
	if r := d.Retires(); len(r) != 1 || r[0].Ref != "L5" || r[0].For != "library.loans" || r[0].Block != InvariantsInfo {
		t.Errorf("retires %+v", r)
	}
	if f := d.ForNodes(); len(f) != 1 || f[0].Ref != "library.loans" {
		t.Errorf("for %+v", f)
	}
	d, _ = Parse([]byte("# R\n\n" + inv("invariant L3: a\nretires L5\n")))
	if got := rulesOf(d, "invariant for"); got != "retires-without-for" || len(d.Invariants()) != 1 {
		t.Errorf("outside a for block: %q", got)
	}
	// A qualified name is no name; a term retires by its name, spaces
	// and all.
	d, _ = Parse([]byte("# R\n\n" + inv("for library\ninvariant library#L3: a\nretires library#L5\n")))
	if got := rulesOf(d, "block for"); got != "name-invalid name-invalid" {
		t.Errorf("qualified: %q", got)
	}
	g0, _ := Parse([]byte("# R\n\n```glossary\nfor library\nretires overdue slip\n```\n"))
	if r := g0.Retires(); len(r) != 1 || r[0].Ref != "overdue slip" {
		t.Errorf("term retires %+v", r)
	}
	g, _ := Parse([]byte("# R\n\n```glossary\nfor library\nterm renewal: Another loan period\nretires fine\n```\n"))
	if ts := g.Glossary(); len(ts) != 1 || ts[0].For != "library" || len(g.Retires()) != 1 {
		t.Errorf("glossary for: %+v %+v", ts, g.Retires())
	}
}

func TestInvariantAnchorsAndGuards(t *testing.T) {
	d, _ := Parse([]byte("# Renewals\n\n## Plan\n\n```invariants\ninvariant I1: a\n```\n\n" + lendingTrace))
	if !d.HasAnchor("plan#I1") || !d.HasAnchor("plan#B1") || d.HasAnchor("plan#I9") || d.HasAnchor("other#I1") {
		t.Error("anchors")
	}
	if g := d.GuardedBy("I1"); len(g) != 1 || g[0].Node != "B1" {
		t.Errorf("guarded by %v", g)
	}
	refs := d.DomainRefs()
	if len(refs) != 1 || refs[0].Text != "loans#I3" {
		t.Errorf("domain refs %v", refs)
	}
	// Dotted domains and the parent plan node.
	d, _ = Parse([]byte("# R\n\n## Plan\n\n" + strings.Replace(lendingTrace, "guards loans#I3", "guards library.reservations#R1\n  guards parent#E1", 1)))
	if refs := d.DomainRefs(); len(refs) != 1 || refs[0].Ref.Domain != "library.reservations" {
		t.Errorf("dotted domain refs %v", refs)
	}
	if refs := d.ParentRefs(); len(refs) != 1 || refs[0].Text != "parent#E1" {
		t.Errorf("parent refs %v", refs)
	}
	// A bad guard is a lexical error.
	bad, _ := Parse([]byte("# R\n\n" + strings.Replace(lendingTrace, "guards I1", "guards no such thing", 1)))
	if got := rulesOf(bad, "block for"); got != "reference-with-spaces" {
		t.Errorf("bad guard: %q", got)
	}
}

func TestDomainBlueprintKeywords(t *testing.T) {
	d, _ := Parse([]byte(loansDomain + "```invariants\nfor loans\ninvariant I1: a\nretires I2\n```\n"))
	if got := rulesOf(d, "invariant for"); got != "for-in-domain for-in-domain" || len(d.Retires()) != 0 {
		t.Errorf("domain: %q", got)
	}
	d, _ = Parse([]byte(loansDomain + "```glossary\nfor loans\nterm loan: a\n```\n"))
	if got := rulesOf(d, "glossary for"); got != "for-in-domain" {
		t.Errorf("domain glossary: %q", got)
	}
}

// An item is named plainly, in a for block too; the message says how.
func TestNamedAsReference(t *testing.T) {
	inv := func(body string) string { return "```invariants\n" + body + "```\n" }
	gloss := func(body string) string { return "```glossary\n" + body + "```\n" }
	for _, c := range []struct{ src, says string }{
		{inv("for library\ninvariant library#L1: x\n"), "write invariant L1; the block is already for library"},
		{inv("for lib/library\nretires lib/library#L1\n"), "write retires L1; the block is already for lib/library"},
		{inv("invariant library#L1: x\n"), "write invariant L1"},
		{gloss("for library\nterm library#queue head: x\n"), "write term queue head; the block is already for library"},
		{gloss("for library\nretires library#loan\n"), "write retires loan; the block is already for library"},
		{gloss("term library#loan: x\n"), "write term loan"},
	} {
		d, err := Parse([]byte("# P\n\n" + c.src))
		if err != nil {
			t.Fatal(err)
		}
		ok := false
		for _, p := range d.Problems() {
			ok = ok || p.Rule == "name-invalid" && strings.HasSuffix(p.Message, c.says)
		}
		if !ok || len(d.Glossary())+len(d.Invariants())+len(d.Retires()) != 0 {
			t.Errorf("%q: %+v", c.src, d.Problems())
		}
	}
}

// A comment is written on every kind of item an anchor may name: a step, a
// condition, an invariant and a goal, under its own heading only.
func TestCommentOnItems(t *testing.T) {
	src := "# Renewals\n\n## Aim\n\n```goals\ngoal G1: a member renews\n```\n\n## Plan\n\n```invariants\ninvariant I1: a\n```\n\n" + strings.Replace(lendingTrace, "guards loans#I3", "guards loans#I3\n  ensures renewed", 1)
	d, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"aim#G1", "plan#I1", "plan#B1", "plan#renewed", "plan", ""} {
		if _, err := Append(d, KindComment, "ola@library.example", time.Now(), a, "", "", "Why?", Signer{}); err != nil {
			t.Errorf("%q: %v", a, err)
		}
	}
	for _, a := range []string{"plan#G1", "aim#I1", "plan#I9"} {
		if _, err := Append(d, KindComment, "ola@library.example", time.Now(), a, "", "", "Why?", Signer{}); !errors.Is(err, ErrNoAnchor) {
			t.Errorf("%q: %v", a, err)
		}
	}
}
