package check_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

// guardsOf is who guards each invariant of the file, as "S1: plan.md C4", and
// "S1 when built: plan.md C4".
func guardsOf(t *testing.T, folder, file string) string {
	t.Helper()
	f := docfolder.New(folder)
	raw, err := os.ReadFile(filepath.Join(folder, file))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := bp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	r := check.Document(doc, check.Options{Domains: f.Tree(), Docs: f})
	rows := check.Matrix(doc, r.Context, f)
	g := check.NewStandings(f.Tree(), f).Guards()
	if !g.Read() {
		t.Error("the folder was not read")
	}
	g.AddGuards(rows, doc)
	var out []string
	list := func(name string, steps []check.Guard) {
		for _, g := range steps {
			s := name + ": "
			if g.Doc != "" {
				s += filepath.Base(g.Doc) + " "
			}
			s += g.Node
			if g.Pinned != "" {
				s += " (" + g.Pinned + ")"
			}
			if g.Removed {
				s += " removed"
			}
			if g.In != "" {
				s += " in " + g.In
			}
			out = append(out, s)
		}
	}
	for _, row := range rows {
		list(row.Ref, row.GuardedBy)
		list(row.Ref+" when built", row.GuardedWhenBuiltBy)
	}
	return strings.Join(out, "\n")
}

// The samples: an invariant shows the steps of every plan that guard it.
func TestGuardsInSamples(t *testing.T) {
	for _, c := range []struct{ folder, file, want string }{
		{"seastar", "seastar.shards-domain.md", "no-lost-message: run-on-another-shard.md C4\nno-lost-message: run-on-another-shard.md C6\nno-lost-message: sleep-when-idle.md C6\n" +
			"sender-frees-message: run-on-another-shard.md C7\ndies-at-home: move-a-connection.md C7\nno-calls-in-a-circle: move-a-connection.md C6"},
		{"seastar", "seastar.disk-domain.md", "awake-for-budget: sleep-when-idle.md C7\nwithin-budget: read-from-disk.md C5"},
		{"healthchecks", "alerting-domain.md", "I1: claim-on-main-thread.md C2\nI1: claim-on-worker.md C3\nI1: missed-job.md C5\nI2: missed-job.md C6"},
		{"library", "holds-on-return.md", "E1: return-creates-hold.md C4"},
		{"library", "team-lending-library-domain.md", "L1: return-creates-hold.md C1"},
		{"library", "team-lending-library.reservations-domain.md", "R1: hold-blocks-lending.md C1\nR1: return-creates-hold.md C3"},
		{"lending", "loans-domain.md", "I1: drop-box-returns.md S1 (loans@v1)\nI2: online-renewals.md B2 (loans@v1)\nI3: online-renewals.md B2 (loans@v1)\n" +
			"I6: overdue-reminders.md S3 (loans@v1)\nI6: overdue-reminders.md D2 (loans@v1)\n" +
			// Brought by the plan, so not in the version it reads.
			"I7: online-renewals.md B3 (loans@v1)\nI7: online-renewals.md C2 (loans@v1)"},
	} {
		if got := guardsOf(t, filepath.Join("..", "..", "samples", c.folder), c.file); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.file, got, c.want)
		}
	}
}

// kalka: kalka.language#built-is-said-apart
func TestGuards(t *testing.T) {
	dir := t.TempDir()
	put := func(name, front, body string) {
		t.Helper()
		if front != "" {
			front = "---\n" + front + "\n---\n\n"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(front+"# "+strings.TrimSuffix(name, ".md")+"\n\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const own = "```invariants\ninvariant N1: A copy has one place\n```\n\n"
	step := func(id string, more ...string) string {
		return "```trace\nlane code\nstep " + id + ": Lend the copy\n  " + strings.Join(more, "\n  ") + "\n```\n\n"
	}
	const epic = "11111111-1111-4111-8111-111111111111"
	put("loans.md", "kalka_kind: domain\nkalka_domain: loans", own+"```invariants\ninvariant L2: A loan ends\n```\n")
	put("desk.md", "kalka_kind: domain\nkalka_domain: loans.desk\nkalka_parent: loans", "")
	put("other-loans.md", "kalka_kind: domain\nkalka_domain: loans\nkalka_team: archive\nkalka_version: 1", own)

	// By the domain, twice in one step, from a subdomain, and marked when
	// the plan removes the step.
	put("a.md", "kalka_parent: loans", step("C1", "guards loans#N1", "guards loans#N1")+step("C2", "guards loans#N1", "change removed"))
	put("b.md", "kalka_parent: loans.desk", step("C1", "guards loans#N1"))
	// The plan's own N1 is not the domain's.
	put("c.md", "kalka_parent: loans", own+step("C1", "guards N1"))
	// An item the plan changes for the domain, by both its names.
	put("d.md", "kalka_parent: loans", strings.Replace(own, "invariants\n", "invariants\nfor loans\n", 1)+step("C1", "guards N1")+step("C2", "guards loans#N1"))
	// Another team's domain of the name.
	put("e.md", "kalka_parent: archive/loans@v1", step("C1", "guards archive/loans#N1"))
	// Not listed: archived, and a trace that was not read. Apart: implemented,
	// without the step it removed.
	put("f.md", "kalka_parent: loans\nkalka_archived: 2026-01-02T03:04:05Z", step("C1", "guards loans#N1"))
	put("done.md", "kalka_parent: loans\nkalka_implemented: 2026-01-02T03:04:05Z", step("C1", "guards loans#N1", "guards loans#L2")+step("C2", "guards loans#N1", "change removed"))
	put("g.md", "kalka_parent: loans", step("C1", "guards loans#N1", "next C9"))
	// A plan node above, and a story that has an N1 of its own.
	put("epic.md", "kalka_id: "+epic+"\nkalka_parent: loans", own)
	put("story.md", "kalka_parent: "+epic, own+step("C1", "guards parent#N1")+step("C2", "guards N1"))

	for file, want := range map[string]string{
		"loans.md": "N1: a.md C1 in trace 1 (a)\nN1: a.md C2 removed in trace 2 (a)\nN1: b.md C1\nN1: d.md C1 in trace 1 (d)\nN1: d.md C2 in trace 2 (d)\nN1 when built: done.md C1 in trace 1 (done)\nL2 when built: done.md C1 in trace 1 (done)",
		"epic.md":  "N1: story.md C1 in trace 1 (story)",
		"c.md":     "N1: C1",
		"story.md": "N1: C2\nparent#N1: C1",
	} {
		if got := guardsOf(t, dir, file); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", file, got, want)
		}
	}
	// With its mark taken away, a plan guards as before.
	put("done.md", "kalka_parent: loans", step("C1", "guards loans#L2")+step("C2", "guards loans#L2", "change removed"))
	if got := guardsOf(t, dir, "loans.md"); !strings.HasSuffix(got, "\nL2: done.md C1 in trace 1 (done)\nL2: done.md C2 removed in trace 2 (done)") {
		t.Errorf("the mark taken away:\n%s", got)
	}
	// A repository's domain has the rule of a plan when it is built: the name
	// says that it is the plan's.
	put("e2.md", "kalka_parent: loans\nkalka_implemented: 2026-01-02T03:04:05Z", "```invariants\nfor loans.desk\ninvariant D1: The desk is staffed\n```\n\n"+step("C1", "guards D1"))
	put("desk.md", "kalka_kind: domain\nkalka_domain: loans.desk\nkalka_parent: loans", "```invariants\ninvariant D1: The desk is staffed\n```\n")
	if got := guardsOf(t, dir, "desk.md"); got != "D1 when built: e2.md C1" {
		t.Errorf("a rule its plan brought: %s", got)
	}

	// A team's document does not take the guards of a repository's.
	if got := guardsOf(t, dir, "other-loans.md"); got != "N1: e.md C1" {
		t.Errorf("another team's: %s", got)
	}

	// A step of another plan does not close a plan's own gap.
	f := docfolder.New(dir)
	raw, _ := os.ReadFile(filepath.Join(dir, "epic.md"))
	doc, err := bp.Parse([]byte(string(raw) + step("C1")))
	if err != nil {
		t.Fatal(err)
	}
	rows := check.Matrix(doc, check.Document(doc, check.Options{Domains: f.Tree(), Docs: f}).Context, f)
	check.NewStandings(f.Tree(), f).Guards().AddGuards(rows, doc)
	if len(rows) != 1 || len(rows[0].Gaps) != 1 || len(rows[0].GuardedBy) != 1 {
		t.Errorf("a gap and a guard elsewhere: %+v", rows)
	}

	// The graph lists what it does not draw, and draws the rest.
	graph := func(file string) (elsewhere, edges int) {
		raw, _ := os.ReadFile(filepath.Join(dir, file))
		doc, _ := bp.Parse(raw)
		g := check.BuildGraph(filepath.Join(dir, file), doc, check.GraphOptions{Options: check.Options{Domains: f.Tree(), Docs: f}})
		for _, n := range g.Nodes {
			elsewhere += len(n.GuardedBy)
		}
		for _, e := range g.Edges {
			if e.Kind == check.EdgeGuards {
				edges++
			}
		}
		return elsewhere, edges
	}
	if a, b := graph("loans.md"); a != 7 || b != 0 {
		t.Errorf("the domain's graph: %d elsewhere, %d drawn", a, b)
	}
	if a, b := graph("epic.md"); b != 2 || a != 7 {
		t.Errorf("the plan node's graph: %d elsewhere, %d drawn", a, b)
	}
}
