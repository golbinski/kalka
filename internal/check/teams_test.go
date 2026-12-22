package check

// Domain trees and plan trees across teams (spec 6.12, 6.18): a domain
// team's root, product teams' subdomains and blueprints below it.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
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
func platform(t *testing.T, extra func(dir string)) (*Folder, string) {
	dir := t.TempDir()
	teamNode(t, dir, "platform", "library", "", 1, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\n"))
	teamNode(t, dir, "platform", "library", "", 2, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\ninvariant L2: A copy is on one loan\n"))
	teamNode(t, dir, "app-a", "library.desk", "platform/library@v1", 1, gloss("term slip: The paper a loan is printed on\n")+invs("invariant K1: A slip names the copy\n"))
	if extra != nil {
		extra(dir)
	}
	return NewFolder(dir), dir
}

func teamPlan(t *testing.T, f *Folder, fm, body string) Result {
	t.Helper()
	d, err := bp.Parse([]byte("---\nkalka_team: app-a\n" + fm + "---\n# Plan\n\n" + body))
	if err != nil {
		t.Fatal(err)
	}
	return Document(d, Options{Domains: f.Tree(), Docs: f})
}

func TestDomainPathAcrossTeams(t *testing.T) {
	f, _ := platform(t, nil)
	r := teamPlan(t, f, "kalka_parent: app-a/library.desk@v1\n", "A member gets a slip.\n\n"+
		"```trace\nlane business\nstep B1: Print the slip\n  guards library#L1\n  guards platform/library#L1\n  guards library.desk#K1\nlane code\n```\n")
	if got := ruleList(r.Problems, "DIR"); got != "" {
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
	// The subdomain sees its parent newer across teams (D005).
	sub := f.Version("app-a", "library.desk", 1)
	if got := ruleList(Document(sub, Options{Domains: f.Tree()}).Problems, "D"); got != "D005" {
		t.Errorf("subdomain: %q", got)
	}
	// A node of a team not held here is not kept here.
	r = teamPlan(t, f, "kalka_parent: app-b/library.shelf@v1\n", "")
	if got := ruleList(r.Problems, "R"); got != "R001" {
		t.Errorf("not kept: %q", got)
	}
}

// Two teams' nodes of one name on the paths: a bare name is D010, a
// prefixed one resolves.
func TestDomainNameCollision(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-a", "library", "", 1, gloss("term shelf: Where copies stand\n")+invs("invariant L1: A shelf holds forty copies\n"))
	})
	r := teamPlan(t, f, "kalka_parent: [app-a/library.desk@v1, app-a/library@v1]\n",
		"```trace\nlane business\nstep B1: Shelve\n  guards library#L1\n  guards platform/library#L1\n  guards app-a/library#L1\nlane code\n```\n\n"+
			"```invariants\nfor library\ninvariant N1: a\n```\n")
	got := ruleList(r.Problems, "D")
	if strings.Count(got, "D010") != 2 {
		t.Errorf("rules %q", got)
		for _, p := range r.Problems {
			t.Log(p.Rule, p.Message)
		}
	}
	for _, p := range r.Problems {
		if p.Rule == "D010" && !strings.Contains(p.Message, "app-a/library") || p.Rule == "D010" && !strings.Contains(p.Message, "platform/library") {
			t.Errorf("message %q", p.Message)
		}
	}
}

// A shared node pinned at two versions is read at the newer, with D004.
func TestSharedNodeAtTwoVersions(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-a", "library.shelf", "platform/library@v2", 1, gloss("term shelf: Where copies stand\n"))
	})
	r := teamPlan(t, f, "kalka_parent: [app-a/library.desk@v1, app-a/library.shelf@v1]\n",
		"```trace\nlane business\nstep B1: Lend\n  guards library#L2\nlane code\n```\n")
	if got := ruleList(r.Problems, "DI"); !strings.Contains(got, "D004") || strings.Contains(got, "I003") {
		t.Errorf("rules %q", got)
	}
	if n, _ := r.Context.Lookup("", "library"); n == nil || n.DomainVersion() != 2 {
		t.Errorf("read at %v", n)
	}
}

// Pins that lead back across teams, with equal domain names, are D003.
func TestCycleAcrossTeams(t *testing.T) {
	dir := t.TempDir()
	teamNode(t, dir, "a", "x", "b/x@v1", 1, "")
	teamNode(t, dir, "b", "x", "a/x@v1", 1, "")
	f := NewFolder(dir)
	r := teamPlan(t, f, "kalka_parent: a/x@v1\n", "")
	if got := ruleList(r.Problems, "D"); !strings.Contains(got, "D003") {
		t.Errorf("rules %q", got)
	}
}

// Siblings of two teams under one node share a term the same way (D008).
func TestSiblingsAcrossTeams(t *testing.T) {
	f, _ := platform(t, func(dir string) {
		teamNode(t, dir, "app-b", "library.kiosk", "platform/library@v1", 1, gloss("term slip: The paper a loan is printed on\n"))
	})
	sub := f.Version("app-a", "library.desk", 1)
	if got := ruleList(Document(sub, Options{Domains: f.Tree()}).Problems, "D"); !strings.Contains(got, "D008") {
		t.Errorf("rules %q", got)
	}
}

// A story's knowledge path holds its epic's own words: redefining one is
// D006, repeating it as is D007.
func TestStoryInheritsEpicWords(t *testing.T) {
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, "", "", "Holds", gloss("term desk hold: A copy kept behind the desk\n"))
		planDoc(t, d, "leaf.md", leafID, epicID, "", "Leaf", gloss("term desk hold: A copy on the trolley\n")+"The desk hold waits.\n")
		planDoc(t, d, "same.md", storyID, epicID, "", "Same", gloss("term desk hold: A copy kept behind the desk\n"))
	})
	for file, want := range map[string]string{"leaf.md": "D006", "same.md": "D007"} {
		raw, _ := os.ReadFile(filepath.Join(c.dir, file))
		d, _ := bp.Parse(raw)
		r := Document(d, Options{Docs: c.f})
		if got := ruleList(r.Problems, "D"); got != want {
			t.Errorf("%s: %q, want %s", file, got, want)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
	_ = raw
	d, _ := bp.Parse([]byte("---\nkalka_parent: " + epicID + "\n---\n# Child\n\nThe desk hold waits.\n"))
	if g := Document(d, Options{Docs: c.f}).Glossary; len(g.Terms) != 1 || g.Terms[0].Definition != "A copy kept behind the desk" {
		t.Errorf("inherited %+v", g)
	}
}

// The same files give the same results whatever order the folder reads.
func TestAcrossTeamsDeterministic(t *testing.T) {
	f, dir := platform(t, nil)
	a := teamPlan(t, f, "kalka_parent: app-a/library.desk@v1\n", "")
	b := teamPlan(t, NewFolder(dir), "kalka_parent: app-a/library.desk@v1\n", "")
	if ruleList(a.Problems, "DIRG") != ruleList(b.Problems, "DIRG") || a.Context.Paths[0].String() != b.Context.Paths[0].String() {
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
	f := NewFolder(dir)
	for _, pins := range []string{"[lib/library.desk@v1, lib/library.fines@v1]", "[lib/library.fines@v1, lib/library.desk@v1]"} {
		// card is free to define again; hold is repeated as v2 has it.
		r := teamPlan(t, f, "kalka_parent: "+pins+"\n", "A booking becomes a hold.\n\n"+
			gloss("term card: The plastic card of a member\nterm hold: A copy kept at the desk for a member\n"))
		if got := ruleList(r.Problems, "DG"); got != "D004 D007" {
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
		// The subdomain's word and the newer parent's differ: D009.
		r = teamPlan(t, f, "kalka_parent: "+pins+"\n", "Print the slip.\n")
		if got := ruleList(r.Problems, "D"); got != "D004 D009" {
			t.Errorf("%s: slip gives %q", pins, got)
		}
	}
}
