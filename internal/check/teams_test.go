package check_test

// Domain trees and plan trees across teams (spec 6.12, 6.18): a domain
// team's root, product teams' subdomains and blueprints below it.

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

// teamNode writes a domain node of a team.
func teamNode(t *testing.T, dir, team, name, parent string, v int, body string) {
	t.Helper()
	fm := "---\nkalka_kind: domain\nkalka_domain: " + name + "\nkalka_team: " + team + "\n"
	if parent != "" {
		fm += "kalka_parent: " + parent + "\n"
	}
	fm += "kalka_version: " + string(rune('0'+v)) + "\n---\n# " + name + "\n\n"
	file := team + "-" + name + "-domain@v" + string(rune('0'+v)) + ".md"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(fm+body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// platform is a domain team's tree with app-a's subdomain below it.
func platform(t *testing.T, extra func(dir string)) (*docfolder.Folder, string) {
	dir := t.TempDir()
	teamNode(t, dir, "platform", "library", "", 1, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\n"))
	teamNode(t, dir, "platform", "library", "", 2, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\ninvariant L2: A copy is on one loan\n"))
	teamNode(t, dir, "app-a", "library.desk", "platform/library@v1", 1, gloss("term slip: The paper a loan is printed on\n")+invs("invariant K1: A slip names the copy\n"))
	if extra != nil {
		extra(dir)
	}
	return docfolder.New(dir), dir
}

func teamPlan(t *testing.T, f *docfolder.Folder, fm, body string) check.Result {
	t.Helper()
	d, err := bp.Parse([]byte("---\nkalka_team: app-a\n" + fm + "---\n# Plan\n\n" + body))
	if err != nil {
		t.Fatal(err)
	}
	return check.Document(d, check.Options{Domains: f.Tree(), Docs: f})
}

func TestDomainPathAcrossTeams(t *testing.T) {
	f, _ := platform(t, nil)
	r := teamPlan(t, f, "kalka_parent: app-a/library.desk@v1\n", "A member gets a slip.\n\n"+
		"```trace\nlane business\nstep B1: Print the slip\n  guards library#L1\n  guards platform/library#L1\n  guards library.desk#K1\nlane code\n```\n")
	if got := ruleList(r.Problems, "domain invariant reference"); got != "" {
		t.Errorf("rules %q", got)
	}
	if len(r.Context.Paths) != 1 || r.Context.Paths[0].String() != "platform/library@v1 › app-a/library.desk@v1" {
		t.Fatalf("path %+v", r.Context.Paths)
	}
	if n, _ := r.Context.Lookup("platform", "library"); n == nil || n.DomainVersion() != 1 {
		t.Errorf("lookup %v", n)
	}
	if len(r.Glossary.Terms) != 4 {
		t.Errorf("terms %+v", r.Glossary.Terms)
	}
	// The subdomain sees its parent newer across teams (parent-domain-newer).
	sub := f.Version("app-a", "library.desk", 1)
	if got := ruleList(check.Document(sub, check.Options{Domains: f.Tree()}).Problems, "domain"); got != "parent-domain-newer" {
		t.Errorf("subdomain: %q", got)
	}
	// A node of a team not held here is not kept here.
	r = teamPlan(t, f, "kalka_parent: app-b/library.shelf@v1\n", "")
	if got := ruleList(r.Problems, "reference"); got != "domain-not-here" {
		t.Errorf("not kept: %q", got)
	}
}

// Two teams' nodes of one name on the paths: a bare name is domain-needs-team, a
// prefixed one resolves.
func TestDomainNameCollision(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-a", "library", "", 1, gloss("term shelf: Where copies stand\n")+invs("invariant L1: A shelf holds forty copies\n"))
	})
	r := teamPlan(t, f, "kalka_parent: [app-a/library.desk@v1, app-a/library@v1]\n",
		"```trace\nlane business\nstep B1: Shelve\n  guards library#L1\n  guards platform/library#L1\n  guards app-a/library#L1\nlane code\n```\n\n"+
			"```invariants\nfor library\ninvariant N1: a\n```\n")
	got := ruleList(r.Problems, "domain")
	if strings.Count(got, "domain-needs-team") != 2 {
		t.Errorf("rules %q", got)
		for _, p := range r.Problems {
			t.Log(p.Rule, p.Message)
		}
	}
	for _, p := range r.Problems {
		if p.Rule == "domain-needs-team" && !strings.Contains(p.Message, "app-a/library") || p.Rule == "domain-needs-team" && !strings.Contains(p.Message, "platform/library") {
			t.Errorf("message %q", p.Message)
		}
	}
}

// A shared node pinned at two versions is read at the newer, with
// ancestor-versions-differ.
func TestSharedNodeAtTwoVersions(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-a", "library.shelf", "platform/library@v2", 1, gloss("term shelf: Where copies stand\n"))
	})
	r := teamPlan(t, f, "kalka_parent: [app-a/library.desk@v1, app-a/library.shelf@v1]\n",
		"```trace\nlane business\nstep B1: Lend\n  guards library#L2\nlane code\n```\n")
	if got := ruleList(r.Problems, "domain invariant"); !strings.Contains(got, "ancestor-versions-differ") || strings.Contains(got, "unknown-invariant") {
		t.Errorf("rules %q", got)
	}
	if n, _ := r.Context.Lookup("", "library"); n == nil || n.DomainVersion() != 2 {
		t.Errorf("read at %v", n)
	}
}

// Pins that lead back across teams, with equal domain names, are parent-cycle.
func TestCycleAcrossTeams(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "a", "x", "b/x@v1", 1, "")
	teamNode(t, dir, "b", "x", "a/x@v1", 1, "")
	f := docfolder.New(dir)
	r := teamPlan(t, f, "kalka_parent: a/x@v1\n", "")
	if got := ruleList(r.Problems, "domain"); !strings.Contains(got, "parent-cycle") {
		t.Errorf("rules %q", got)
	}
}

// Siblings of two teams under one node share a term the same way
// (term-shared-by-siblings).
func TestSiblingsAcrossTeams(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-b", "library.kiosk", "platform/library@v1", 1, gloss("term slip: The paper a loan is printed on\n"))
	})
	sub := f.Version("app-a", "library.desk", 1)
	if got := ruleList(check.Document(sub, check.Options{Domains: f.Tree()}).Problems, "domain"); !strings.Contains(got, "term-shared-by-siblings") {
		t.Errorf("rules %q", got)
	}
}

// A story's knowledge path holds its epic's own words: redefining one is
// term-redefined, repeating it as is term-repeated.
func TestStoryInheritsEpicWords(t *testing.T) {
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, "", "", "Holds", gloss("term desk hold: A copy kept behind the desk\n"))
		planDoc(t, d, "leaf.md", leafID, epicID, "", "Leaf", gloss("term desk hold: A copy on the trolley\n")+"The desk hold waits.\n")
		planDoc(t, d, "same.md", storyID, epicID, "", "Same", gloss("term desk hold: A copy kept behind the desk\n"))
	})
	for file, want := range map[string]string{"leaf.md": "term-redefined", "same.md": "term-repeated"} {
		raw, _ := os.ReadFile(filepath.Join(c.dir, file))
		d, _ := bp.Parse(raw)
		r := check.Document(d, check.Options{Docs: c.f})
		if got := ruleList(r.Problems, "domain"); got != want {
			t.Errorf("%s: %q, want %s", file, got, want)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
	_ = raw
	d, _ := bp.Parse([]byte("---\nkalka_parent: " + epicID + "\n---\n# Child\n\nThe desk hold waits.\n"))
	if g := check.Document(d, check.Options{Docs: c.f}).Glossary; len(g.Terms) != 1 || g.Terms[0].Definition != "A copy kept behind the desk" {
		t.Errorf("inherited %+v", g)
	}
}

// The same files give the same results whatever order the folder reads.
func TestAcrossTeamsDeterministic(t *testing.T) {
	f, dir := platform(t, nil)
	a := teamPlan(t, f, "kalka_parent: app-a/library.desk@v1\n", "")
	b := teamPlan(t, docfolder.New(dir), "kalka_parent: app-a/library.desk@v1\n", "")
	if ruleList(a.Problems, "domain invariant reference glossary") != ruleList(b.Problems, "domain invariant reference glossary") || a.Context.Paths[0].String() != b.Context.Paths[0].String() {
		t.Error("results differ")
	}
}

// The words of a shared node are the newer version's, whichever domain
// kalka_parent names first: a changed definition, an alias that became a
// term and a word that was dropped.
func TestSharedNodeWordsAtTheNewerVersion(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "lib", "library", "", 1, gloss("term hold: A member's place in the queue for a title\n  alias booking\nterm card: The paper card of a member\n"))
	teamNode(t, dir, "lib", "library", "", 2, gloss("term hold: A copy kept at the desk for a member\nterm booking: A member's place in the queue for a title\nterm slip: A note in a kept copy\n"))
	teamNode(t, dir, "lib", "library.desk", "lib/library@v1", 1, gloss("term slip: The paper a loan is printed on\n"))
	teamNode(t, dir, "lib", "library.fines", "lib/library@v2", 1, gloss("term fine: What a late member owes\n"))
	f := docfolder.New(dir)
	for _, pins := range []string{"[lib/library.desk@v1, lib/library.fines@v1]", "[lib/library.fines@v1, lib/library.desk@v1]"} {
		// card is free to define again; hold is repeated as v2 has it.
		r := teamPlan(t, f, "kalka_parent: "+pins+"\n", "A booking becomes a hold.\n\n"+
			gloss("term card: The plastic card of a member\nterm hold: A copy kept at the desk for a member\n"))
		if got := ruleList(r.Problems, "domain glossary"); got != "ancestor-versions-differ term-repeated" {
			t.Errorf("%s: rules %q", pins, got)
		}
		var got []string
		for _, x := range r.Glossary.Terms {
			got = append(got, x.Domain+"#"+x.Term+": "+x.Definition)
		}
		slices.Sort(got)
		want := []string{
			"#card: The plastic card of a member",
			"library#booking: A member's place in the queue for a title",
			"library#hold: A copy kept at the desk for a member",
			"library#slip: A note in a kept copy",
			"library.desk#slip: The paper a loan is printed on",
			"library.fines#fine: What a late member owes",
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n%s", pins, strings.Join(got, "\n"))
		}
		// The subdomain's word and the newer parent's differ: word-ambiguous.
		r = teamPlan(t, f, "kalka_parent: "+pins+"\n", "Print the slip.\n")
		if got := ruleList(r.Problems, "domain"); got != "ancestor-versions-differ word-ambiguous" {
			t.Errorf("%s: slip gives %q", pins, got)
		}
	}
}

// Two teams' domains of one name are two domains: a word both define
// differently is written with its team (word-ambiguous), as an invariant is
// (domain-needs-team).
func TestWordOfTwoTeams(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "tl", "library", "", 1, gloss("term hold: A member's place in the queue for a title\nterm copy: One item on the shelf\n")+invs("invariant L1: A hold ends after a year\n"))
	teamNode(t, dir, "pf", "library", "", 1, gloss("term hold: A copy kept at the desk for a member\nterm copy: One item on the shelf\n")+invs("invariant L1: A hold ends after a week\n"))
	f := docfolder.New(dir)
	for _, pins := range []string{"[tl/library@v1, pf/library@v1]", "[pf/library@v1, tl/library@v1]"} {
		for _, c := range []struct{ body, want string }{
			{"A hold ends.\n", "word-ambiguous"},
			{"A library#hold ends.\n", "word-ambiguous"},
			{"An xx/library#hold ends.\n", "word-ambiguous"},
			{"A tl/library#hold ends, a pf/library#hold starts.\n", ""},
			{"A copy is lent.\n", ""}, // both say the same
		} {
			r := teamPlan(t, f, "kalka_parent: "+pins+"\n", c.body)
			if got := ruleList(r.Problems, "domain glossary"); got != c.want {
				t.Errorf("%s %q: %q, want %q", pins, c.body, got, c.want)
			}
			for _, p := range r.Problems {
				if p.Rule == "word-ambiguous" && !strings.Contains(p.Message, "pf/library#hold or tl/library#hold") {
					t.Errorf("word-ambiguous: %s", p.Message)
				}
			}
			for _, x := range r.Glossary.Terms {
				if x.Term == "hold" && (len(x.Rules) != 1 || !strings.HasPrefix(x.Rules[0].Ref, x.Domain+"#")) {
					t.Errorf("%s hold: rules %+v", x.Domain, x.Rules)
				}
			}
		}
		// changes takes one team's word, and only that team's rule is at risk.
		r := teamPlan(t, f, "kalka_parent: "+pins+"\n", "```trace\nlane business\nstep B1: Keep it longer\n  changes pf/library#hold\n```\n")
		if len(r.Divergences) != 1 || len(r.Divergences[0]) != 1 || !strings.HasPrefix(r.Divergences[0][0].Detail, "pf/library#L1") {
			t.Errorf("%s: divergences %+v", pins, r.Divergences)
		}
	}
	// The agent's context has both, each under its team's name.
	d, err := bp.Parse([]byte("---\nkalka_team: tl\nkalka_parent: [tl/library@v1, pf/library@v1]\n---\n# Plan\n\nA tl/library#hold ends.\n"))
	if err != nil {
		t.Fatal(err)
	}
	c := check.Context("plan.md", d, check.Options{Domains: f.Tree(), Docs: f}, false)
	if len(c.Terms) == 0 || c.Terms[0].Ref != "tl/library#hold" {
		t.Errorf("terms %+v", c.Terms)
	}
	var refs []string
	for _, p := range c.Invariants.Domains {
		for _, l := range p.Invariants {
			refs = append(refs, l.Ref)
		}
	}
	if got := strings.Join(refs, " "); got != "tl/library#L1 pf/library#L1" {
		t.Errorf("invariants %q", got)
	}
}

// The agent's context prints a shared node's invariants once, at the
// version read, whichever path comes first.
func TestContextReadsTheNewerVersion(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: A hold lasts seven days\n"))
	teamNode(t, dir, "lib", "library", "", 2, invs("invariant L1: A hold lasts three days\n"))
	teamNode(t, dir, "lib", "library.desk", "lib/library@v1", 1, "")
	teamNode(t, dir, "lib", "library.fines", "lib/library@v2", 1, "")
	f := docfolder.New(dir)
	for _, pins := range []string{"[lib/library.desk@v1, lib/library.fines@v1]", "[lib/library.fines@v1, lib/library.desk@v1]"} {
		d, err := bp.Parse([]byte("---\nkalka_team: lib\nkalka_parent: " + pins + "\n---\n# Plan\n\nA hold.\n"))
		if err != nil {
			t.Fatal(err)
		}
		md := check.Context("plan.md", d, check.Options{Domains: f.Tree(), Docs: f}, false).Markdown()
		if strings.Contains(md, "seven days") || strings.Count(md, "three days") != 1 || !strings.Contains(md, "library@v1 (read at v2), library.desk@v1") {
			t.Errorf("%s:\n%s", pins, md)
		}
	}
}

// The rules of a term are those of every node the plan rests on, each once,
// the shared parent's first, and a subdomain's rule goes with the word as
// the subdomain means it.
func TestRulesOfASharedTerm(t *testing.T) {
	dir := t.TempDir()
	loan := gloss("term loan: One copy lent to one member\n")
	teamNode(t, dir, "lib", "library", "", 1, loan+invs("invariant L1: A loan has one member\n"))
	teamNode(t, dir, "lib", "library", "", 2, gloss("term loan: One copy lent to one member\nterm slip: A note in a kept copy\n")+invs("invariant L1: A loan has one member and one slip\n"))
	teamNode(t, dir, "lib", "library.desk", "lib/library@v1", 1, gloss("term slip: The paper a loan is printed on\n")+invs("invariant K1: A loan starts with a slip\n"))
	teamNode(t, dir, "lib", "library.fines", "lib/library@v2", 1, invs("invariant F1: A loan returned late is fined\n"))
	teamNode(t, dir, "lib", "library.shelf", "lib/library@v2", 1, invs("invariant S1: A copy on loan has no place\n"))
	f := docfolder.New(dir)
	for pins, want := range map[string]string{
		"[lib/library.fines@v1, lib/library.shelf@v1]": "library#L1 library.fines#F1 library.shelf#S1",
		"[lib/library.shelf@v1, lib/library.fines@v1]": "library#L1 library.shelf#S1 library.fines#F1",
		"[lib/library.desk@v1, lib/library.fines@v1]":  "library#L1 library.desk#K1 library.fines#F1",
	} {
		r := teamPlan(t, f, "kalka_parent: "+pins+"\n", "A loan ends.\n")
		got := map[string]string{}
		for _, x := range r.Glossary.Terms {
			var refs []string
			for _, u := range x.Rules {
				refs = append(refs, u.Ref)
			}
			got[x.Domain+"#"+x.Term] = strings.Join(refs, " ")
		}
		if got["library#loan"] != want {
			t.Errorf("%s: loan has %q, want %q", pins, got["library#loan"], want)
		}
		if strings.Contains(pins, "desk") && (got["library.desk#slip"] != "library.desk#K1" || got["library#slip"] != "library#L1") {
			t.Errorf("slip: %v", got)
		}
	}
}

// A story's domains are its epic's: with the epic not here they are not
// known, so a reference to one is not judged; an epic that names none is
// where the pin is missing.
func TestDomainRefOfAStory(t *testing.T) {
	story := func(dir string) {
		teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: A copy is on one loan\n"))
		planDoc(t, dir, "story.md", storyID, epicID, "kalka_team: lib\n", "Story", "```trace\nlane business\nstep B1: Lend\n  guards library#L1\n  guards library#L9\n```\n")
	}
	epic := func(parent string) func(dir string) {
		return func(dir string) {
			story(dir)
			planDoc(t, dir, "epic.md", epicID, parent, "kalka_team: lib\n", "Lending", "Text.\n")
		}
	}
	for _, c := range []struct {
		name  string
		write func(dir string)
		want  string
		says  string
	}{
		{"epic not here", story, "parent-not-found", "references to domain invariants were not checked"},
		{"its parent not here", epic(otherID), "parent-not-found", "references to domain invariants were not checked"},
		{"epic names no domain", epic(""), "unknown-invariant unknown-invariant", `its epic "Lending" rests on no domain version`},
		{"epic names it", epic("lib/library@v1"), "unknown-invariant", "library@v1 has no invariant L9"},
	} {
		p := plans(t, c.write)
		raw, err := os.ReadFile(filepath.Join(p.dir, "story.md"))
		if err != nil {
			t.Fatal(err)
		}
		d, err := bp.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		r := check.Document(d, check.Options{Domains: p.f.Tree(), Docs: p.f})
		if got := ruleList(r.Problems, "plan invariant reference domain"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if !slices.ContainsFunc(r.Problems, func(p bp.Problem) bool { return strings.Contains(p.Message, c.says) }) {
			t.Errorf("%s: %+v", c.name, r.Problems)
		}
		gaps := strings.Join(check.Context("story.md", d, check.Options{Domains: p.f.Tree(), Docs: p.f}, false).Gaps.NotHere, "\n")
		if strings.Contains(gaps, "library#L1") != (c.name == "epic names no domain") {
			t.Errorf("%s: gaps %s", c.name, gaps)
		}
	}
	// Only the file: the plan nodes above were not looked up.
	p := plans(t, story)
	raw, _ := os.ReadFile(filepath.Join(p.dir, "story.md"))
	d, _ := bp.Parse(raw)
	if got := ruleList(check.Document(d, check.Options{}).Problems, "plan invariant reference domain"); got != "plans-not-here" {
		t.Errorf("only the file: %q", got)
	}
}

// An invariant a plan changes in a block for its node is one invariant,
// under its id and the node's names for it.
func TestChangedInvariantHasOneRow(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: A hold lasts seven days\ninvariant L2: A copy is on one loan\n"))
	f := docfolder.New(dir)
	for _, c := range []struct{ guard, want string }{
		{"L1", ""}, {"library#L1", ""}, {"lib/library#L1", ""},
		{"library#L2", "invariant-unguarded"},
		{"library#N1", "invariant-unguarded unknown-invariant"},
	} {
		body := "```invariants\nfor library\ninvariant L1: A hold lasts three days\ninvariant N1: A hold is kept at one desk\n```\n\n" +
			"```trace\nlane business\nstep B1: End the hold\n  guards " + c.guard + "\nstep B2: Move the copy\n  guards N1\n```\n"
		if c.guard == "library#N1" {
			body = strings.Replace(body, "  guards N1\n", "", 1)
		}
		d, err := bp.Parse([]byte("---\nkalka_team: lib\nkalka_parent: lib/library@v1\n---\n# Plan\n\n" + body))
		if err != nil {
			t.Fatal(err)
		}
		o := check.Options{Domains: f.Tree(), Docs: f}
		r := check.Document(d, o)
		got := strings.Fields(ruleList(r.Problems, "invariant"))
		slices.Sort(got)
		if strings.Join(got, " ") != c.want {
			t.Errorf("guards %s: %v, want %s", c.guard, got, c.want)
		}
		if strings.HasSuffix(c.guard, "L1") {
			rows := check.Matrix(d, r.Context, f)
			if len(rows) != 2 || rows[0].Was != "A hold lasts seven days" || len(rows[0].GuardedBy) != 1 || strings.Join(rows[0].Also, " ") != "lib/library#L1 library#L1" {
				t.Errorf("guards %s: rows %+v", c.guard, rows)
			}
			md := check.Context("plan.md", d, o, false).Markdown()
			if !strings.Contains(md, "library#L1: A hold lasts seven days (B1 guards it; the document changes it, in a block for library)") {
				t.Errorf("guards %s: %s", c.guard, md)
			}
		}
	}
}

// One document of a plan tree says what becomes of a domain's item
// (inherited-item-redefined), and the documents below it read the item as
// that one changes it.
func TestDomainItemChangedTwice(t *testing.T) {
	inv := func(s string) string { return "```invariants\nfor library\n" + s + "\n```\n\n" }
	term := func(s string) string { return "```glossary\nfor library\n" + s + "\n```\n\n" }
	const changed, retired = "invariant L1: A hold lasts three days", "retires L1"
	for _, c := range []struct{ name, epic, story, want, says string }{
		{"change, change", inv(changed), inv("invariant L1: Two days"), "inherited-item-redefined", `"Shorter holds", a plan node above, already changes library#L1; change it there, or guard it as library#L1`},
		{"retire, change", inv(retired), inv(changed), "inherited-item-redefined", "already retires library#L1"},
		{"change, retire", inv(changed), inv(retired), "inherited-item-redefined", "already changes library#L1"},
		{"add, add", inv("invariant N1: x"), inv("invariant N1: y"), "inherited-item-redefined", "already adds N1 to library; change it there, or guard it as parent#N1"},
		{"terms", term("term hold: Kept three days"), term("term Hold: Kept at the desk"), "inherited-item-redefined", "term Hold: \"Shorter holds\", a plan node above, already changes library#hold; change it there"},
		{"another item", inv(changed), inv("invariant L2: x"), "", ""},
		{"the epic's own L1", invs("invariant L1: The epic's own"), inv(changed), "", ""},
		{"an own id reused", invs("invariant E1: x"), invs("invariant E1: y"), "inherited-item-redefined", "name it as parent#E1"},
	} {
		p := plans(t, func(dir string) {
			teamNode(t, dir, "lib", "library", "", 1, gloss("term hold: A copy kept for a member\n")+invs("invariant L1: A hold lasts seven days\ninvariant L2: A copy is on one loan\n"))
			planDoc(t, dir, "epic.md", epicID, "lib/library@v1", "kalka_team: lib\n", "Shorter holds", c.epic)
			planDoc(t, dir, "story.md", storyID, epicID, "kalka_team: lib\n", "Desk", c.story)
		})
		d := docOf(t, p.dir, "story.md")
		r := check.Document(d, check.Options{Domains: p.f.Tree(), Docs: p.f})
		if got := ruleList(r.Problems, "plan invariant domain"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if c.says != "" && !slices.ContainsFunc(r.Problems, func(p bp.Problem) bool { return strings.Contains(p.Message, c.says) }) {
			t.Errorf("%s: %+v", c.name, r.Problems)
		}
	}

	p := plans(t, func(dir string) {
		teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: A hold lasts seven days\n"))
		planDoc(t, dir, "epic.md", epicID, "lib/library@v1", "kalka_team: lib\n", "Shorter holds", inv(changed))
		planDoc(t, dir, "story.md", storyID, epicID, "kalka_team: lib\n", "Desk", "```trace\nlane business\nstep B1: End it\n  guards library#L1\n```\n")
	})
	d := docOf(t, p.dir, "story.md")
	o := check.Options{Domains: p.f.Tree(), Docs: p.f}
	r := check.Document(d, o)
	if got := ruleList(r.Problems, "plan invariant domain"); got != "" {
		t.Errorf("rules %q", got)
	}
	if row := check.Matrix(d, r.Context, p.f)[0]; row.Statement != "A hold lasts three days" || row.Was != "A hold lasts seven days" || row.By != "Shorter holds" {
		t.Errorf("row %+v", row)
	}
	if md := check.Context("story.md", d, o, false).Markdown(); strings.Contains(md, "seven days") || !strings.Contains(md, `library#L1: A hold lasts three days (B1 guards it; as "Shorter holds" changes it)`) {
		t.Errorf("%s", md)
	}
}

func docOf(t *testing.T, dir, file string) *bp.Document {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	d, err := bp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// parent-cycle says which pin leads back, and to a reader outside the circle that
// the mistake is in the domain's document.
func TestCycleMessages(t *testing.T) {
	self, loop := t.TempDir(), t.TempDir()
	teamNode(t, self, "lib", "library", "", 1, "")
	teamNode(t, self, "lib", "library", "lib/library@v1", 2, "")
	teamNode(t, self, "lib", "library.desk", "lib/library@v2", 1, "")
	teamNode(t, loop, "lib", "library", "lib/library.desk@v1", 1, "")
	teamNode(t, loop, "lib", "library.desk", "lib/library@v1", 1, "")
	teamNode(t, loop, "lib", "library.desk.till", "lib/library.desk@v1", 1, "")
	const own = "library names its own version 1 as its parent; versions already follow each other, so remove kalka_parent"
	const theirs = "the mistake is in the domain document of library"
	const outside = "the mistake is in those domain documents, not in this one"
	for _, c := range []struct {
		dir, file, pin, says, not string
	}{
		{self, "lib-library-domain@v2.md", "", own, ""},
		{self, "lib-library.desk-domain@v1.md", "", theirs, own},
		{self, "", "lib/library@v2", theirs, own},
		{loop, "lib-library.desk-domain@v1.md", "", "the domain pins lead back to library.desk", outside},
		{loop, "lib-library.desk.till-domain@v1.md", "", outside, ""},
		{loop, "", "lib/library.desk@v1", outside, ""},
	} {
		f := docfolder.New(c.dir)
		var r check.Result
		if c.file != "" {
			r = check.Document(docOf(t, c.dir, c.file), check.Options{Domains: f.Tree(), Docs: f})
		} else {
			r = teamPlan(t, f, "kalka_parent: "+c.pin+"\n", "Text.\n")
		}
		if got := ruleList(r.Problems, "domain"); got != "parent-cycle" {
			t.Errorf("%s%s: rules %q", c.file, c.pin, got)
		}
		for _, p := range r.Problems {
			if p.Rule == "parent-cycle" && (!strings.Contains(p.Message, c.says) || c.not != "" && strings.Contains(p.Message, c.not)) {
				t.Errorf("%s%s: %s", c.file, c.pin, p.Message)
			}
		}
	}
}

// A new child is looked for in the team it would be founded in: the
// blueprint's own when bare, the one written otherwise.
func TestFoundingTeam(t *testing.T) {
	const again, other = "so this would found it again", "or write for app-a/library.renewals to found another one in app-a"
	for _, c := range []struct{ held, ref, says string }{
		{"", "library.renewals", ""},
		{"", "app-a/library.renewals", ""},
		{"", "pf/library.renewals", ""},
		{"app-a", "library.renewals", "app-a/library.renewals exists (v1)"},
		{"app-a", "app-a/library.renewals", again},
		{"app-a", "pf/library.renewals", ""},
		{"pf", "library.renewals", other},
		{"pf", "app-a/library.renewals", ""},
		{"pf", "pf/library.renewals", again},
		{"", "app-a/desk.renewals", "no node of that name"},
	} {
		dir := t.TempDir()
		teamNode(t, dir, "pf", "library", "", 1, "")
		if c.held != "" {
			teamNode(t, dir, c.held, "library.renewals", "pf/library@v1", 1, "")
		}
		r := teamPlan(t, docfolder.New(dir), "kalka_parent: pf/library@v1\n", invs("for "+c.ref+"\ninvariant N1: x\n"))
		var got string
		for _, p := range r.Problems {
			if p.Rule == "for-off-path" {
				got += p.Message
			}
		}
		if (c.says == "") != (got == "") || !strings.Contains(got, c.says) {
			t.Errorf("held in %q, for %s: %q", c.held, c.ref, got)
		}
	}
}

// A plan's entry that only adds to one above has no effect: term-redefined
// says where the addition goes. One that adds nothing is term-repeated.
func TestAddsToATerm(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "lib", "library", "", 1, gloss("term loan: One copy lent\n  form loans\n"))
	for _, c := range []struct{ entry, rule, says string }{
		{"term loan: One copy lent\n", "term-repeated", "adds nothing"},
		{"term Loan: one copy  lent\n  form loans\n", "term-repeated", "adds nothing"},
		{"term loan: One copy lent\n  alias lending\n", "term-redefined", "alias lending here has no effect; write the entry in a block for library"},
		{"term loan: One copy lent\n  form lent\n", "term-redefined", "form lent here has no effect"},
		{"term loan: Something else\n", "term-redefined", "already defined on the domain path"},
	} {
		r := teamPlan(t, docfolder.New(dir), "kalka_parent: lib/library@v1\n", gloss(c.entry))
		if got := ruleList(r.Problems, "domain"); got != c.rule || !strings.Contains(fmt.Sprint(r.Problems), c.says) {
			t.Errorf("%q: %s %v", c.entry, got, r.Problems)
		}
	}
}
