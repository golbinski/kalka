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
	f   *docfolder.Folder
}

func (c planCase) check(t *testing.T, file, parts string) (string, check.Result) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(c.dir, file))
	if err != nil {
		t.Fatal(err)
	}
	d, err := bp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	r := check.Document(d, check.Options{Docs: c.f})
	return ruleList(r.Problems, parts), r
}

func plans(t *testing.T, write func(dir string)) planCase {
	dir := t.TempDir()
	write(dir)
	return planCase{dir, docfolder.New(dir)}
}

func states(ns []check.GoalNode) string {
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
//
// kalka: kalka.language#computed-states
func TestGoalStates(t *testing.T) {
	tree := func(status string) string {
		c := plans(t, func(dir string) {
			planDoc(t, dir, "epic.md", epicID, "", status, "Holds", goals(epicGoals))
			planDoc(t, dir, "story.md", storyID, epicID, status, "Return creates a hold", goals("goal S1: A return creates a hold\n  realizes parent#G1\n"))
			planDoc(t, dir, "leaf.md", leafID, storyID, status, "Hold record", goals(strings.Replace(leafGoal, "parent#G1", "parent#S1", 1)))
		})
		raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
		d, _ := bp.Parse(raw)
		return states(check.GoalTree(d, c.f))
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
		{"open epic, unclaimed goal", "epic.md", func(d string) { epic(d, "", goals(epicGoals)); leaf(d, epicID, "", goals(leafGoal)) }, "goal-unclaimed"},
		{"claimed goal", "epic.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(leafGoal))
		}, ""},
		{"parent not here", "leaf.md", func(d string) { leaf(d, otherID, "", goals(leafGoal)) }, "parent-not-found"},
		{"parent with no kalka_parent", "leaf.md", func(d string) {
			leaf(d, "", "", goals(leafGoal))
		}, "parent-reference-without-parent"},
		{"no such goal on the parent", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(strings.Replace(leafGoal, "G1", "G9", 1)))
		}, "unknown-goal"},
		{"inherited invariant reused", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n")+invs("invariant E1: A hold is never lent\n"))
			leaf(d, epicID, "", goals(leafGoal)+invs("invariant E1: Something looser\n"))
		}, "inherited-item-redefined"},
		{"inherited invariant guarded", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n")+invs("invariant E1: A hold is never lent\n"))
			leaf(d, epicID, "", goals(leafGoal)+"```trace\nlane business\nstep B1: Return\n  realizes AC1\n  guards parent#E1\nlane code\nstep C1: x\n  realizes B1\n  ref gh:a.go\n```\n")
		}, ""},
		{"no such inherited invariant", "leaf.md", func(d string) {
			epic(d, "", goals("goal G1: x\n"))
			leaf(d, epicID, "", goals(leafGoal)+"```trace\nlane business\nstep B1: Return\n  realizes AC1\n  guards parent#E7\nlane code\nstep C1: x\n  realizes B1\n  ref gh:a.go\n```\n")
		}, "unknown-invariant"},
		{"cycle", "leaf.md", func(d string) {
			planDoc(t, d, "a.md", epicID, leafID, "", "A", "")
			leaf(d, epicID, "", "")
		}, "parent-cycle"},
	} {
		got, r := plans(t, c.write).check(t, c.file, "plan invariant")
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
	if got, r := c.check(t, "leaf.md", "plan"); got != "" {
		t.Errorf("grandparent: %q %+v", got, r.Problems)
	}
	raw, _ := os.ReadFile(filepath.Join(c.dir, "epic.md"))
	ed, _ := bp.Parse(raw)
	if got := states(check.GoalTree(ed, c.f)); got != "goal G1=claimed[goal S1=unclaimed goal AC1=unclaimed]" {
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
	if got := states(check.GoalTree(ed, c.f)); got != "goal G1=claimed[goal G1=claimed[goal AC1=unclaimed]]" {
		t.Errorf("shadowed tree %s", got)
	}
	// Not looked up at all: plans-not-here, nothing else.
	raw, _ = os.ReadFile(filepath.Join(c.dir, "leaf.md"))
	d, _ := bp.Parse(raw)
	if got := ruleList(check.Document(d, check.Options{}).Problems, "plan"); got != "plans-not-here" {
		t.Errorf("no docs: %q", got)
	}
}

// The goals block's own rules: the form of realizes, own goals named,
// circles; and the acceptance level gets no goal-unclaimed.
func TestGoalsBlock(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{leafGoal, ""},
		{"goal G1: x\n  realizes library#G2\n", "realizes-not-a-goal"},
		{"goal G1: x\n  realizes G7\n", "unknown-goal"},
		{"goal G1: x\ngoal G2: y\n  realizes G1\n", ""},
		{"goal G1: x\n  realizes G2\ngoal G2: y\n  realizes G1\n", "goal-cycle"},
	} {
		d, _ := bp.Parse([]byte("# Plan\n\n" + goals(c.body)))
		if got := ruleList(d.Problems(), "plan"); got != c.want {
			t.Errorf("%q: %q, want %q", c.body, got, c.want)
		}
	}
	// A step of the first lane realizes a goal; one below does not, and a
	// trace makes an unrealized goal a warning.
	trace := "```trace\nlane a\nstep B1: x\n  realizes G1\nlane b\nstep C1: y\n  realizes B1\n```\n"
	d, _ := bp.Parse([]byte("# Plan\n\n## Goals\n\n" + goals("goal G1: x\ngoal G2: y\n") + strings.Replace(trace, "  realizes B1\n", "  realizes B1\n  realizes G2\n", 1)))
	if got := ruleList(d.Problems(), "trace"); got != "realizes-not-above" {
		t.Errorf("goal below the first lane: %q", got)
	}
	d, _ = bp.Parse([]byte("# Plan\n\n## Goals\n\n" + goals("goal G1: x\ngoal G2: y\n") + trace))
	if n := d.Traces()[0].Node("B1"); n == nil || len(n.Goals) != 1 || n.Goals[0] != "G1" {
		t.Errorf("step goals %+v", n)
	}
	if got := ruleList(check.Document(d, check.Options{}).Problems, "plan"); got != "goal-unclaimed" {
		t.Errorf("unrealized with a trace: %q", got)
	}
	if got := states(check.GoalTree(d, nil)); got != "goal G1=claimed[step B1] goal G2=unclaimed" {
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
	ctx := check.Context("leaf.md", d, check.Options{Docs: c.f, Domains: f.Tree()}, false)
	if len(ctx.Goals) != 1 || ctx.Goals[0].Doc.Issue != "jira:DEV-100" || len(ctx.Invariants.Plan) != 1 {
		t.Fatalf("plan %+v %+v", ctx.Goals, ctx.Invariants.Plan)
	}
	if len(ctx.Invariants.Domains) != 1 || !slices.Equal(ctx.Invariants.Domains[0].Nodes, []string{"library@v2", "library.reservations@v1"}) {
		t.Fatalf("domains %+v", ctx.Invariants.Domains)
	}
	md := ctx.Markdown()
	for _, want := range []string{"### DEV-100 Holds (parent)", "- goal G1: The queue head learns", "- parent#E1: A hold is never lent", "## Focus: Hold record", "### Domain path lending/library.reservations@v1"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "secret") {
		t.Error("a sibling is in the context")
	}
}

// A missing ancestor is parent-not-found and its invariants are not checked
// against; with only the files checked, a parent not among them is
// plans-not-here, and goal coverage is not judged without the children.
func TestPlanNotHere(t *testing.T) {
	const rootID = "2c7e4a19-5d3b-4f80-a6e1-9b0d8c3f7a25"
	c := plans(t, func(d string) {
		planDoc(t, d, "epic.md", epicID, rootID, "", "Epic", goals("goal G1: x\n"))
		planDoc(t, d, "leaf.md", leafID, epicID, "", "Hold record", goals(leafGoal))
	})
	got, r := c.check(t, "leaf.md", "plan invariant")
	if got != "parent-not-found" || !strings.Contains(r.Problems[len(r.Problems)-1].Message, `"Epic", a plan node above`) {
		t.Errorf("grandparent missing: %q %+v", got, r.Problems)
	}

	dir := t.TempDir()
	planDoc(t, dir, "epic.md", epicID, "", "kalka_status: closed\n", "Holds", goals(epicGoals))
	planDoc(t, dir, "leaf.md", leafID, epicID, "", "Hold record", goals(leafGoal))
	only := func(files ...string) *docfolder.Folder {
		f := docfolder.New()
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
		{"epic.md", []string{"epic.md"}, "plans-not-here"},
		{"leaf.md", []string{"leaf.md"}, "plans-not-here"},
		{"epic.md", []string{"epic.md", "leaf.md"}, "goal-unclaimed"},
		{"leaf.md", []string{"leaf.md", "epic.md"}, ""},
	} {
		raw, _ := os.ReadFile(filepath.Join(dir, x.file))
		d, _ := bp.Parse(raw)
		if got := ruleList(check.Document(d, check.Options{Docs: only(x.given...)}).Problems, "plan"); got != x.want {
			t.Errorf("%s given %v: %q, want %q", x.file, x.given, got, x.want)
		}
	}
}

// A goal realizing two own goals claims both and is drawn under them; one
// naming an own goal that does not exist is a root of its own (unknown-goal).
func TestOwnGoals(t *testing.T) {
	d, _ := bp.Parse([]byte("# Plan\n\n" + goals("goal G1: x\ngoal G2: y\ngoal AC1: z\n  realizes G1\n  realizes G2\ngoal AC2: v\n  realizes G9\n")))
	if got := states(check.GoalTree(d, nil)); got != "goal G1=claimed[goal AC1=unclaimed] goal G2=claimed[goal AC1=unclaimed] goal AC2=unclaimed" {
		t.Errorf("tree %s", got)
	}
	for _, p := range d.Problems() {
		if p.Rule == "unknown-goal" && p.Line != 10 {
			t.Errorf("unknown-goal at line %d, want the realizes line 10", p.Line)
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
	got, r := c.check(t, "leaf.md", "plan")
	if got != "parent-cycle" || !strings.Contains(r.Problems[len(r.Problems)-1].Message, "above this document") {
		t.Errorf("%q %+v", got, r.Problems)
	}
}

// layered is a goals block of levels of two goals, each serving both goals
// of the level above: the ways to the top double with every level.
func layered(levels int) string {
	var b strings.Builder
	for l := range levels {
		for _, side := range []string{"a", "b"} {
			fmt.Fprintf(&b, "goal L%d%s: x\n", l, side)
			if l > 0 {
				fmt.Fprintf(&b, "  realizes L%da\n  realizes L%db\n", l-1, l-1)
			}
		}
	}
	return "# Plan\n\n" + goals(b.String())
}

// A goal that serves several is under each, with its claimants the first
// time only, so the tree grows with the goals and not with the ways through
// them.
func TestSharedGoals(t *testing.T) {
	d, _ := bp.Parse([]byte(layered(3)))
	const first = "goal L0a=claimed[goal L1a=claimed[goal L2a=unclaimed goal L2b=unclaimed] goal L1b=claimed[goal L2a=unclaimed goal L2b=unclaimed]]"
	const again = " goal L0b=claimed[goal L1a=claimed goal L1b=claimed]"
	tree := check.GoalTree(d, nil)
	if got := states(tree); got != first+again {
		t.Errorf("tree %s", got)
	}
	if n := tree[0].Claimants[0]; n.Repeat {
		t.Error("L1a is a repeat the first time")
	}
	if n := tree[1].Claimants[0]; !n.Repeat {
		t.Error("L1a is no repeat the second time")
	}

	// 30 levels have about a billion ways to the top.
	d, _ = bp.Parse([]byte(layered(30)))
	n := 0
	var walk func(ns []check.GoalNode)
	walk = func(ns []check.GoalNode) {
		for _, g := range ns {
			n++
			walk(g.Claimants)
		}
	}
	walk(check.GoalTree(d, nil))
	if n < 60 || n > 240 {
		t.Errorf("%d nodes for 60 goals", n)
	}
	if got := ruleList(d.Problems(), "plan"); got != "" {
		t.Errorf("rules %q", got)
	}
}

// A shared goal nothing realizes is one goal-unclaimed, not one per goal it serves.
func TestSharedGoalUnclaimedOnce(t *testing.T) {
	d, _ := bp.Parse([]byte("# Plan\n\n" + goals("goal G1: x\ngoal G2: y\ngoal AC1: z\n  realizes G1\n  realizes G2\n") + "```trace\nlane a\nstep A1: x\n```\n"))
	if got := ruleList(check.Document(d, check.Options{}).Problems, "plan"); got != "goal-unclaimed" {
		t.Errorf("rules %q, want one goal-unclaimed", got)
	}
}

// A trace with an error may hold what a goal or an invariant waits for, so
// goal-unclaimed and invariant-unguarded wait until it is read; a document
// says which one below it is broken (plans-not-here).
func TestBrokenTraceHoldsCoverageBack(t *testing.T) {
	const items = "```invariants\ninvariant N1: A member is told once\n```\n\n"
	trace := func(next string) string {
		return "```trace\nlane business\nstep B1: Tell the member\n  realizes G1\n  next " + next + "\nstep B2: List who was told\n```\n\n"
	}
	valid := "```trace\nlane business\nstep A1: Something else\n```\n"
	for _, c := range []struct{ name, body, want string }{
		{"read", trace("B2"), "goal-unclaimed invariant-unguarded"},
		{"broken", trace("B9"), ""},
		{"broken beside a valid one", trace("B9") + valid, ""},
	} {
		d, _ := bp.Parse([]byte("# Plan\n\n" + goals("goal G1: x\ngoal G2: y\n") + items + c.body))
		r := check.Document(d, check.Options{})
		if got := ruleList(r.Problems, "plan invariant"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if gap := slices.Contains(check.Matrix(d, r.Context, nil)[0].Gaps, "unguarded"); gap != (c.want != "") {
			t.Errorf("%s: unguarded %v", c.name, gap)
		}
		if got := states(check.GoalTree(d, nil)); (got == "goal G1 goal G2") != (c.want == "") {
			t.Errorf("%s: tree %s", c.name, got)
		}
	}

	for _, c := range []struct{ name, next, want string }{{"read", "B2", "goal-unclaimed"}, {"broken", "B9", "plans-not-here"}} {
		p := plans(t, func(dir string) {
			planDoc(t, dir, "epic.md", epicID, "", "", "Holds", goals(epicGoals))
			planDoc(t, dir, "story.md", storyID, epicID, "", "Return creates a hold", "Text.\n")
			planDoc(t, dir, "leaf.md", leafID, storyID, "", "Hold record", strings.Replace(trace(c.next), "realizes G1", "realizes parent#G1", 1))
		})
		got, r := p.check(t, "epic.md", "plan")
		if got != c.want {
			t.Errorf("%s below: %q, want %q", c.name, got, c.want)
		}
		if c.next == "B9" && !slices.ContainsFunc(r.Problems, func(p bp.Problem) bool {
			return strings.Contains(p.Message, `a trace of "Hold record", below this document, has an error`)
		}) {
			t.Errorf("%+v", r.Problems)
		}
		if u := contextIn(t, p.dir, "story.md", false).Gaps.Unclaimed; u.LookedFor != (c.next == "B2") {
			t.Errorf("%s: unclaimed of the parent %+v", c.name, u)
		}
	}
}

// A step the plan removes guards nothing once it is carried out:
// invariant-unguarded says so, and the lists still show where the rule was
// kept.
func TestRemovedGuard(t *testing.T) {
	plan := func(also string) *bp.Document {
		d, _ := bp.Parse([]byte("# Plan\n\n```invariants\ninvariant N1: A member is told once\n```\n\n" +
			"```trace\nlane business\nstep B1: Tell by phone\n  guards N1\n  change removed\n  next B2\nstep B2: Tell by mail\n" + also + "```\n"))
		return d
	}
	for _, c := range []struct{ also, want, lists string }{
		{"", "invariant-unguarded", "B1-"},
		{"  guards N1\n", "", "B1- B2"},
	} {
		d := plan(c.also)
		r := check.Document(d, check.Options{})
		if got := ruleList(r.Problems, "invariant"); got != c.want {
			t.Errorf("%q: rules %q, want %q", c.also, got, c.want)
		}
		for _, p := range r.Problems {
			if p.Rule == "invariant-unguarded" && !strings.Contains(p.Message, "only B1 guards it, and the plan removes that step") {
				t.Errorf("invariant-unguarded: %s", p.Message)
			}
		}
		row := check.Matrix(d, r.Context, nil)[0]
		var got []string
		for _, n := range row.GuardedBy {
			if n.Removed {
				n.Node += "-"
			}
			got = append(got, n.Node)
		}
		if strings.Join(got, " ") != c.lists || slices.Contains(row.Gaps, "unguarded") != (c.want != "") {
			t.Errorf("%q: row %+v", c.also, row)
		}
	}
	// A guard on nothing is an error on a removed step too.
	d, _ := bp.Parse([]byte("# Plan\n\n```trace\nlane business\nstep B1: x\n  guards N9\n  change removed\n```\n"))
	if got := ruleList(d.Problems(), "invariant"); got != "unknown-invariant" {
		t.Errorf("rules %q", got)
	}
}

// A long chain is no circle: plans, domains and goals are followed to
// their ends, and a real circle is found at any depth.
func TestLongChains(t *testing.T) {
	const n = 100
	id := func(i int) string { return fmt.Sprintf("8d1c0f2a-4b7e-4c39-9a51-%012d", i) }
	chain := func(top string) planCase {
		return plans(t, func(dir string) {
			teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: x\n"))
			for i := range n {
				parent := top
				if i > 0 {
					parent = id(i - 1)
				}
				planDoc(t, dir, fmt.Sprintf("p%d.md", i), id(i), parent, "kalka_team: lib\n", fmt.Sprintf("Plan %d", i), "```trace\nlane a\nstep A1: x\n  guards library#L1\n```\n")
			}
		})
	}
	last := fmt.Sprintf("p%d.md", n-1)
	for _, c := range []struct{ top, want string }{{"lib/library@v1", ""}, {id(n / 2), "parent-cycle"}, {id(n - 1), "parent-cycle"}} {
		p := chain(c.top)
		if got := ruleList(check.Document(docOf(t, p.dir, last), check.Options{Domains: p.f.Tree(), Docs: p.f}).Problems, "plan invariant domain reference"); got != c.want {
			t.Errorf("top %s: %q, want %q", c.top, got, c.want)
		}
	}

	dir, name := t.TempDir(), "a"
	teamNode(t, dir, "lib", name, "", 1, "")
	for range 39 {
		teamNode(t, dir, "lib", name+".b", "lib/"+name+"@v1", 1, "")
		name += ".b"
	}
	f := docfolder.New(dir)
	r := teamPlan(t, f, "kalka_parent: lib/"+name+"@v1\n", "Text.\n")
	if got := ruleList(r.Problems, "domain reference"); got != "" || len(r.Context.Paths[0].Nodes) != 40 {
		t.Errorf("domains: %q, %d nodes", got, len(r.Context.Paths[0].Nodes))
	}

	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "goal G%d: x\n", i)
		if i > 0 {
			fmt.Fprintf(&b, "  realizes G%d\n", i-1)
		}
	}
	d, _ := bp.Parse([]byte("# Plan\n\n" + goals(b.String()) + fmt.Sprintf("```trace\nlane a\nstep A1: x\n  realizes G%d\n```\n", n-1)))
	if got := ruleList(check.Document(d, check.Options{}).Problems, "plan"); got != "" {
		t.Errorf("goals: %q", got)
	}
}

// A term lists the rules of the whole path that mention it: the domain's,
// one the plan changes in its words, the plans' above, and its own.
func TestTermRulesOfThePlan(t *testing.T) {
	epic, story := "8d1c0f2a-4b7e-4c39-9a51-000000000001", "8d1c0f2a-4b7e-4c39-9a51-000000000002"
	build := func(top string) planCase {
		return plans(t, func(dir string) {
			teamNode(t, dir, "lib", "library", "", 1, gloss("term loan: One copy lent\n")+invs("invariant L1: A loan lasts three weeks\ninvariant L2: A loan has one copy\ninvariant L3: A loan is free\n"))
			change := ""
			if top != "" {
				change = invs("for library\ninvariant L1: A loan lasts two weeks\nretires L3\n")
			}
			planDoc(t, dir, "epic.md", epic, top, "kalka_team: lib\n", "Epic", gloss("term reminder: A message before the end\n")+invs("invariant N1: One reminder per loan\n")+change)
			planDoc(t, dir, "story.md", story, epic, "kalka_team: lib\n", "Story", invs("invariant N2: No reminder for a lost copy\n"))
		})
	}
	const l1, l2 = "library#L1: A loan lasts two weeks (as the plan changes it)", "library#L2: A loan has one copy"
	for _, c := range []struct{ top, file, term, want string }{
		{"lib/library@v1", "epic.md", "loan", l1 + "|" + l2 + "|N1: One reminder per loan"},
		{"lib/library@v1", "epic.md", "reminder", "N1: One reminder per loan"},
		{"lib/library@v1", "story.md", "loan", l1 + "|" + l2 + "|parent#N1: One reminder per loan"},
		{"lib/library@v1", "story.md", "reminder", "parent#N1: One reminder per loan|N2: No reminder for a lost copy"},
		{"", "epic.md", "reminder", "N1: One reminder per loan"},
		{"", "story.md", "reminder", "parent#N1: One reminder per loan|N2: No reminder for a lost copy"},
	} {
		p := build(c.top)
		tc, err := check.TermContext(docOf(t, p.dir, c.file), check.Options{Domains: p.f.Tree(), Docs: p.f}, c.term)
		if err != nil {
			t.Errorf("%s, %s of %q: %v", c.file, c.term, c.top, err)
			continue
		}
		_, md, _ := strings.Cut(check.TermMarkdown(tc), "- invariants that mention it:\n  - ")
		if got := strings.ReplaceAll(strings.TrimSpace(md), "\n  - ", "|"); got != c.want {
			t.Errorf("%s, %s of %q:\n got %s\nwant %s", c.file, c.term, c.top, got, c.want)
		}
		if c.term == "reminder" && tc.Ref != "reminder" {
			t.Errorf("ref %q", tc.Ref)
		}
	}
}

// A reference to a plan node above or to a domain in the wrong case says
// which name is there.
func TestCaseHints(t *testing.T) {
	epic, story := "8d1c0f2a-4b7e-4c39-9a51-000000000001", "8d1c0f2a-4b7e-4c39-9a51-000000000002"
	p := plans(t, func(dir string) {
		teamNode(t, dir, "lib", "library", "", 1, invs("invariant L1: x\n"))
		planDoc(t, dir, "epic.md", epic, "lib/library@v1", "kalka_team: lib\n", "Epic", goals("goal G1: x\n")+invs("invariant N1: x\n"))
		planDoc(t, dir, "story.md", story, epic, "kalka_team: lib\n", "Story", "```trace\nlane desk\nstep A1: x\n  realizes parent#g1\n  guards parent#n1\n  guards library#l1\n```\n")
	})
	got := fmt.Sprint(check.Document(docOf(t, p.dir, "story.md"), check.Options{Domains: p.f.Tree(), Docs: p.f}).Problems)
	for _, want := range []string{"did you mean parent#G1?", "did you mean parent#N1?", "did you mean library#L1?"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}

// Naming a goal, an invariant or a step in prose, or in an item's text,
// links it and no more; the attribute of a typed block is what counts.
//
// kalka: kalka.language#prose-is-not-coverage
func TestProseClaimsNothing(t *testing.T) {
	plan := func(b1, c1 string) (*bp.Document, check.Result) {
		d, _ := bp.Parse([]byte("# Plan\n\nB1 realizes G1 and guards N1, and C1 realizes B1.\n\n" +
			goals("goal G1: A member is told once\n") + invs("invariant N1: A member is told once, see G1\n") +
			"```trace\nlane business\nstep B1: Tell the member, which realizes G1 and guards N1\n" + b1 +
			"lane code\nstep C1: Send the mail, which realizes B1\n  ref gh:a.go\n" + c1 + "```\n"))
		return d, check.Document(d, check.Options{})
	}
	for _, c := range []struct{ name, b1, c1, goal, rules, guards, classes string }{
		{"named in prose", "", "", "unclaimed", "goal-unclaimed invariant-unguarded", "", "implementation-only unrealized"},
		{"written as attributes", "  realizes G1\n  guards N1\n", "  realizes B1\n", "claimed[step B1]", "", "B1", ""},
	} {
		d, r := plan(c.b1, c.c1)
		if got := states(check.GoalTree(d, nil)); got != "goal G1="+c.goal {
			t.Errorf("%s: %s", c.name, got)
		}
		if got := ruleList(r.Problems, "plan invariant"); got != c.rules {
			t.Errorf("%s: rules %q, want %q", c.name, got, c.rules)
		}
		var guards, classes []string
		for _, g := range d.GuardedBy("N1") {
			guards = append(guards, g.Node)
		}
		for _, v := range check.Divergences(d, check.Options{})[0] {
			classes = append(classes, v.Class)
		}
		slices.Sort(classes)
		if strings.Join(guards, " ") != c.guards || strings.Join(classes, " ") != c.classes {
			t.Errorf("%s: guarded by %v, divergences %v", c.name, guards, classes)
		}
	}
}
