package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

const (
	epicID  = "8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11"
	storyID = "3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803"
	leafID  = "6a4c2e18-7b3d-4f91-8c05-d2e9a1b7f430"
	otherID = "9f2b7d41-0c6e-4a85-b3d9-51e8c7a2f064"
)

// planDoc writes a document of the plan graph.
func planDoc(t *testing.T, dir, file, id, parent, extra, title, body string) {
	t.Helper()
	fm := "---\nkalka_id: " + id + "\n"
	if parent != "" {
		fm += "kalka_parent: " + parent + "\n"
	}
	fm += extra + "---\n# " + title + "\n\n"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(fm+body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func goals(body string) string { return "```goals\n" + body + "```\n\n" }

const epicGoals = "goal G1: The queue head learns that a copy waits\ngoal G2: A held copy is not lent to anyone else\n"

const leafGoal = "goal AC1: The queue head is notified once\n  realizes parent#G1\n"

type planCase struct {
	dir string
	f   *Folder
}

func (c planCase) check(t *testing.T, file, prefixes string) (string, Result) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(c.dir, file))
	if err != nil {
		t.Fatal(err)
	}
	d, err := bp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	r := Document(d, Options{Docs: c.f})
	return ruleList(r.Problems, prefixes), r
}

func plans(t *testing.T, write func(dir string)) planCase {
	dir := t.TempDir()
	write(dir)
	return planCase{dir, NewFolder(dir)}
}

func states(ns []GoalNode) string {
	var out []string
	for _, n := range ns {
		s := n.Kind + " " + n.ID
		if n.State != "" {
			s += "=" + n.State
		}
		if len(n.Claimants) > 0 {
			s += "[" + states(n.Claimants) + "]"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

// Goal states are computed: unclaimed or claimed, through any depth
// (spec 6.18); kalka_status: closed is an ordinary label that changes
// nothing.
func TestGoalStates(t *testing.T) {
	tree := func(status string) string {
		c := plans(t, func(dir string) {
			planDoc(t, dir, "epic.md", epicID, "", status, "Holds", goals(epicGoals))
			planDoc(t, dir, "story.md", storyID, epicID, status, "Return creates a hold", goals("goal S1: A return creates a hold\n  realizes parent#G1\n"))
			planDoc(t, dir, "leaf.md", leafID, storyID, status, "Hold record", goals(strings.Replace(leafGoal, "parent#G1", "parent#S1", 1)))
		})
		raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
		d, _ := bp.Parse(raw)
		return states(GoalTree(d, c.f))
	}
	want := "goal G1=claimed[goal S1=claimed[goal AC1=unclaimed]] goal G2=unclaimed"
	for _, status := range []string{"", "kalka_status: closed\n"} {
		if got := tree(status); got != want {
			t.Errorf("status %q:\n got %s\nwant %s", status, got, want)
		}
	}
}

func TestPlanRules(t *testing.T) {
	epic := func(dir, extra, body string) { planDoc(t, dir, "epic.md", epicID, "", extra, "Holds", body) }
	leaf := func(dir, parent, extra, body string) {
		planDoc(t, dir, "leaf.md", leafID, parent, extra, "Hold record", body)
	}
	for _, c := range []struct {
		name, file string
		write      func(dir string)
		want       string
	}{
		{"open epic, unclaimed goal", "epic.md", func(d string) { epic(d, "", goals(epicGoals)); leaf(d, epicID, "", goals(leafGoal)) }, "P030"},
		{"claimed goal", "epic.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(leafGoal))
		}, ""},
		{"parent not here", "leaf.md", func(d string) { leaf(d, otherID, "", goals(leafGoal)) }, "P010"},
		{"parent with no kalka_parent", "leaf.md", func(d string) {
			leaf(d, "", "", goals(strings.Replace(leafGoal, "parent#G1", "G1", 1)+"goal G1: x\n")+invs("affects parent#E1\n"))
		}, "P021"},
		{"no such goal on the parent", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(strings.Replace(leafGoal, "G1", "G9", 1)))
		}, "P020"},
		{"inherited invariant reused", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n")+invs("invariant E1: A hold is never lent\n"))
			leaf(d, epicID, "", goals(leafGoal)+invs("invariant E1: Something looser\n  verified-by x\n"))
		}, "P023"},
		{"inherited invariant guarded", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n")+invs("invariant E1: A hold is never lent\n"))
			leaf(d, epicID, "", goals(leafGoal)+invs("affects parent#E1\n")+"```trace\nlane business\nstep B1: Return\n  realizes AC1\n  guards parent#E1\nlane code\nstep C1: x\n  realizes B1\n  ref gh:a.go\n```\n")
		}, ""},
		{"no such inherited invariant", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(leafGoal)+invs("affects parent#E7\n"))
		}, "I020"},
		{"cycle", "leaf.md", func(d string) {
			planDoc(t, d, "a.md", epicID, leafID, "", "A", "")
			leaf(d, epicID, "", "")
		}, "P012"},
	} {
		got, r := plans(t, c.write).check(t, c.file, "PI")
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
			for _, p := range r.Problems {
				t.Log(p.Rule, p.Message)
			}
		}
	}
	// parent#<id> names the nearest plan node above with that goal: the
	// grandparent's when the parent has none, and it claims it there.
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, "", "", "Holds", goals("goal G1: x\n"))
		planDoc(t, d, "story.md", storyID, epicID, "", "Story", goals("goal S1: y\n  realizes parent#G1\n"))
		leaf(d, storyID, "", goals(leafGoal))
	})
	if got, r := c.check(t, "leaf.md", "P"); got != "" {
		t.Errorf("grandparent: %q %+v", got, r.Problems)
	}
	raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
	ed, _ := bp.Parse(raw)
	if got := states(GoalTree(ed, c.f)); got != "goal G1=claimed[goal S1=unclaimed goal AC1=unclaimed]" {
		t.Errorf("grandparent tree %s", got)
	}
	// The parent's own G1 shadows the grandparent's.
	c = plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, "", "", "Holds", goals("goal G1: x\n"))
		planDoc(t, d, "story.md", storyID, epicID, "", "Story", goals("goal G1: y\n  realizes parent#G1\n"))
		leaf(d, storyID, "", goals(leafGoal))
	})
	raw, _ = os.ReadFile(filepath.Join(c.dir, "epic.md"))
	ed, _ = bp.Parse(raw)
	if got := states(GoalTree(ed, c.f)); got != "goal G1=claimed[goal G1=claimed[goal AC1=unclaimed]]" {
		t.Errorf("shadowed tree %s", got)
	}
	// Not looked up at all: P011, nothing else.
	raw, _ = os.ReadFile(filepath.Join(c.dir, "leaf.md"))
	d, _ := bp.Parse(raw)
	if got := ruleList(Document(d, Options{}).Problems, "P"); got != "P011" {
		t.Errorf("no docs: %q", got)
	}
}

// The goals block's own rules: the form of realizes, own goals named,
// circles; and the acceptance level gets no P030.
func TestGoalsBlock(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{leafGoal, ""},
		{"goal G1: x\n  realizes library#G2\n", "P004"},
		{"goal G1: x\n  realizes G7\n", "P020"},
		{"goal G1: x\ngoal G2: y\n  realizes G1\n", ""},
		{"goal G1: x\n  realizes G2\ngoal G2: y\n  realizes G1\n", "P005"},
	} {
		d, _ := bp.Parse([]byte("# Plan\n\n" + goals(c.body)))
		if got := ruleList(d.Problems(), "P"); got != c.want {
			t.Errorf("%q: %q, want %q", c.body, got, c.want)
		}
	}
	// A step of the first lane realizes a goal; one below does not, and a
	// trace makes an unrealized goal a warning.
	trace := "```trace\nlane a\nstep B1: x\n  realizes G1\nlane b\nstep C1: y\n  realizes B1\n```\n"
	d, _ := bp.Parse([]byte("# Plan\n\n## Goals\n\n" + goals("goal G1: x\ngoal G2: y\n") + strings.Replace(trace, "  realizes B1\n", "  realizes B1\n  realizes G2\n", 1)))
	if got := ruleList(d.Problems(), "T"); got != "T040" {
		t.Errorf("goal below the first lane: %q", got)
	}
	d, _ = bp.Parse([]byte("# Plan\n\n## Goals\n\n" + goals("goal G1: x\ngoal G2: y\n") + trace))
	if n := d.Traces()[0].Node("B1"); n == nil || len(n.Goals) != 1 || n.Goals[0] != "G1" {
		t.Errorf("step goals %+v", n)
	}
	if got := ruleList(Document(d, Options{}).Problems, "P"); got != "P030" {
		t.Errorf("unrealized with a trace: %q", got)
	}
	if got := states(GoalTree(d, nil)); got != "goal G1=claimed[step B1] goal G2=unclaimed" {
		t.Errorf("tree %s", got)
	}
}

// kalka context: the parent's goals the document realizes, the
// invariants above it, and the domain terms it uses (spec 6.18); a
// sibling is named where it claims a goal, never quoted.
func TestAgentContext(t *testing.T) {
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, "", "kalka_issue: jira:DEV-100\nkalka_parent: lending/library.reservations@v1\n", "Holds", goals(epicGoals)+invs("invariant E1: A hold is never lent\n"))
		planDoc(t, d, "leaf.md", leafID, epicID, "", "Hold record", goals(leafGoal))
		planDoc(t, d, "sibling.md", storyID, epicID, "", "Sibling", goals("goal AC7: secret\n  realizes parent#G2\n"))
	})
	f := library(t, nil)
	raw, _ := os.ReadFile(filepath.Join(c.dir, "leaf.md"))
	d, _ := bp.Parse(raw)
	ctx := Context("leaf.md", d, Options{Docs: c.f, Domains: f.Tree()}, false)
	if len(ctx.Goals) != 1 || ctx.Goals[0].Doc.Issue != "jira:DEV-100" || len(ctx.Invariants.Plan) != 1 {
		t.Fatalf("plan %+v %+v", ctx.Goals, ctx.Invariants.Plan)
	}
	if len(ctx.Invariants.Domains) != 1 || !slices.Equal(ctx.Invariants.Domains[0].Nodes, []string{"library@v2", "library.reservations@v1"}) {
		t.Fatalf("domains %+v", ctx.Invariants.Domains)
	}
	md := ctx.Markdown()
	for _, want := range []string{"### DEV-100 Holds (parent)", "- goal G1: The queue head learns", "- parent#E1: A hold is never lent", "## Focus: Hold record", "### Domain path lending/library.reservations@v1", "library.reservations#R2 refines loan"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "secret") {
		t.Error("a sibling is in the context")
	}
}

// A missing ancestor is P010 and its invariants are not checked against;
// with only the files checked, a parent not among them is P011, and goal
// coverage is not judged without the children.
func TestPlanNotHere(t *testing.T) {
	const rootID = "2c7e4a19-5d3b-4f80-a6e1-9b0d8c3f7a25"
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, rootID, "", "Epic", goals("goal G1: x\n"))
		planDoc(t, d, "leaf.md", leafID, epicID, "", "Hold record", goals(leafGoal)+invs("affects parent#R1\n"))
	})
	got, r := c.check(t, "leaf.md", "PI")
	if got != "P010" || !strings.Contains(r.Problems[len(r.Problems)-1].Message, `"Epic", a plan node above`) {
		t.Errorf("grandparent missing: %q %+v", got, r.Problems)
	}

	dir := t.TempDir()
	planDoc(t, dir, "epic.md", epicID, "", "kalka_status: closed\n", "Holds", goals(epicGoals))
	planDoc(t, dir, "leaf.md", leafID, epicID, "", "Hold record", goals(leafGoal))
	only := func(files ...string) *Folder {
		f := NewFolder()
		for _, x := range files {
			f.Add(filepath.Join(dir, x))
		}
		return f
	}
	for _, x := range []struct {
		file  string
		given []string
		want  string
	}{
		{"epic.md", []string{"epic.md"}, "P011"},
		{"leaf.md", []string{"leaf.md"}, "P011"},
		{"epic.md", []string{"epic.md", "leaf.md"}, "P030"},
		{"leaf.md", []string{"leaf.md", "epic.md"}, ""},
	} {
		raw, _ := os.ReadFile(filepath.Join(dir, x.file))
		d, _ := bp.Parse(raw)
		if got := ruleList(Document(d, Options{Docs: only(x.given...)}).Problems, "P"); got != x.want {
			t.Errorf("%s given %v: %q, want %q", x.file, x.given, got, x.want)
		}
	}
}

// A goal realizing two own goals claims both and is drawn under them; one
// naming an own goal that does not exist is a root of its own (P020).
func TestOwnGoals(t *testing.T) {
	d, _ := bp.Parse([]byte("# Plan\n\n" + goals("goal G1: x\ngoal G2: y\ngoal AC1: z\n  realizes G1\n  realizes G2\ngoal AC2: v\n  realizes G9\n")))
	if got := states(GoalTree(d, nil)); got != "goal G1=claimed[goal AC1=unclaimed] goal G2=claimed[goal AC1=unclaimed] goal AC2=unclaimed" {
		t.Errorf("tree %s", got)
	}
	for _, p := range d.Problems() {
		if p.Rule == "P020" && p.Line != 10 {
			t.Errorf("P020 at line %d, want the realizes line 10", p.Line)
		}
	}
}

// A cycle above the document says where it is.
func TestCycleAbove(t *testing.T) {
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, storyID, "", "Epic", "")
		planDoc(t, d, "story.md", storyID, epicID, "", "Story", "")
		planDoc(t, d, "leaf.md", leafID, storyID, "", "Leaf", "")
	})
	got, r := c.check(t, "leaf.md", "P")
	if got != "P012" || !strings.Contains(r.Problems[len(r.Problems)-1].Message, "above this document") {
		t.Errorf("%q %+v", got, r.Problems)
	}
}
