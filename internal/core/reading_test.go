package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
)

// parsedBy is how many texts f parses.
func parsedBy(f func()) int64 {
	was := bp.Parsed.Load()
	f()
	return bp.Parsed.Load() - was
}

// Opened a second time with nothing changed, a document parses nothing again.
func TestOpenedAgainParsesNothing(t *testing.T) {
	open := func(d *Node, path string) {
		t.Helper()
		if _, err := d.Document(t.Context(), path); err != nil {
			t.Fatal(err)
		}
	}
	d, err := OpenProject(filepath.Join("..", "..", "design"), Options{ConfigDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range d.Store.List() {
		open(d, in.Path)
		if n := parsedBy(func() { open(d, in.Path) }); n != 0 {
			t.Errorf("%s: %d texts parsed", in.Rel, n)
		}
	}

	// In a team, with a domain of two versions and plans above and below.
	depot, courier, dpath, did := domainWith(t)
	path, id, r := approvedPlan(t, courier, "renewals.md", renewalPlan)
	courier.write("story.md", "---\nkalka_parent: "+id+"\n---\n# Remind\n\n```trace\nlane code\nstep C1: Remind\n  guards parent#N1\n```\n")
	waitStored(t, courier, courier.path("story.md"), "Remind")
	courier.replicate(depot)
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: r.Proposed[0].Proposal, All: true}); err != nil {
		t.Fatal(err)
	}
	depot.release(dpath, "")
	depot.replicate(courier)
	for _, p := range []string{path, courier.path("story.md"), must(courier.teamFile(did))} {
		open(courier.d, p)
		if n := parsedBy(func() { open(courier.d, p) }); n != 0 {
			t.Errorf("%s: %d texts parsed", p, n)
		}
	}
}

// guardsOf is the rules of the domain id as n sees them, each with the steps
// that guard it, those of implemented plans after a slash, and what is pending.
func (n *node) guardsOf(t *testing.T, id string) string {
	t.Helper()
	v, err := n.d.Document(t.Context(), n.d.rel(must(n.teamFile(id))))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range v.Invariants {
		s := r.ID
		for _, g := range r.GuardedBy {
			s += " " + g.Node
		}
		for _, g := range r.GuardedWhenBuiltBy {
			s += " /" + g.Node
		}
		if r.Pending != nil {
			s += " pending"
		}
		for _, o := range r.From {
			if o.Linked {
				s += " linked"
			}
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// What a document says of others is new at once, after every kind of change.
func TestChangesAreSeenAtOnce(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	want := func(when string, n *node, want string) {
		t.Helper()
		if got := n.guardsOf(t, did); got != want {
			t.Errorf("%s: %s\nwant %s", when, got, want)
		}
	}
	const trace = "\n```trace\nlane code\nstep C1: Work out the due date\n  guards N1\nstep C2: Count the loans\n  guards loans#L1\n```\n"
	path, id, r := approvedPlan(t, courier, "renewals.md", renewalPlan+trace)
	plan := func() string { return must(courier.teamFile(id)) }
	want("an approval", courier, "L1 C2, L2, L3")
	courier.replicate(depot)
	want("a sync", depot, "L1 C2, L2, L3")
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: r.Proposed[0].Proposal, Adopt: map[string]string{"N1": "N1", "L2": "", "L3": "", "renewal": ""}}); err != nil {
		t.Fatal(err)
	}
	want("an adoption", depot, "L1 C2, L2 pending, N1 C1 pending")
	editFile(t, depot, dpath, "invariant L1:", "invariant L4: A loan ends\ninvariant L1:")
	want("an edit of the domain", depot, "L4, L1 C2, L2 pending, N1 C1 pending")
	depot.release(dpath, "")
	if _, err := depot.d.Link(dpath, "L4", id); err != nil {
		t.Fatal(err)
	}
	want("a link", depot, "L4 pending linked, L1 C2, L2 pending, N1 C1 pending")
	depot.replicate(courier)
	want("a sync back", courier, "L4 pending linked, L1 C2, L2 pending, N1 C1 pending")

	if _, err := courier.d.Implement(path, true); err != nil {
		t.Fatal(err)
	}
	want("a mark", courier, "L4 linked, L1 /C2, L2, N1 /C1")
	if _, err := courier.d.Implement(plan(), false); err != nil {
		t.Fatal(err)
	}
	want("a mark taken away", courier, "L4 pending linked, L1 C2, L2 pending, N1 C1 pending")

	// By hand, of the same length and at the same time: the text decides.
	// Others see it once it is released.
	p := plan()
	st, raw := must2(os.Stat(p)), must2(os.ReadFile(p))
	if err := os.WriteFile(p, []byte(strings.Replace(string(raw), "guards loans#L1", "guards loans#L4", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	want("an edit not released", courier, "L4 pending linked, L1 C2, L2 pending, N1 C1 pending")
	courier.release(p, "")
	want("a release", courier, "L4 C2 pending linked, L1, L2 pending, N1 C1 pending")
	if err := courier.d.Archive(plan(), true); err != nil {
		t.Fatal(err)
	}
	want("archived", courier, "L4 pending linked, L1, L2 pending, N1 pending")
	if err := courier.d.Archive(plan(), false); err != nil {
		t.Fatal(err)
	}
	want("not archived", courier, "L4 C2 pending linked, L1, L2 pending, N1 C1 pending")
	moved := filepath.Join(filepath.Dir(plan()), "other-name.md")
	if err := os.Rename(plan(), moved); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the list to have the new name", func() bool { p, _ := courier.teamFile(id); return p == moved })
	want("moved", courier, "L4 C2 pending linked, L1, L2 pending, N1 C1 pending")
	if err := courier.d.Delete(plan()); err != nil {
		t.Fatal(err)
	}
	want("deleted", courier, "L4 pending linked, L1, L2 pending, N1 pending")
}

// Several requests at once, while a file changes: each answer is one state
// of the folder, and the race detector finds nothing.
func TestOpenedByManyAtOnce(t *testing.T) {
	dir := t.TempDir()
	put := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("loans.md", "---\nkalka_kind: domain\nkalka_domain: loans\n---\n# Loans\n\n```invariants\ninvariant L1: One loan at a time\ninvariant L2: A loan ends\n```\n")
	plan := func(rule string) string {
		return "---\nkalka_parent: loans\n---\n# Lend\n\n```trace\nlane code\nstep C1: Lend it\n  guards loans#" + rule + "\n```\n"
	}
	put("lend.md", plan("L1"))
	for i := range 6 {
		put(fmt.Sprintf("more%d.md", i), plan("L2"))
	}
	d, err := OpenProject(dir, Options{ConfigDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			for range 20 {
				v, err := d.Document(t.Context(), filepath.Join(dir, "loans.md"))
				if err != nil {
					t.Error(err)
					return
				}
				a, b := len(v.Invariants[0].GuardedBy), len(v.Invariants[1].GuardedBy)
				// On Windows a file may be missing while it is replaced.
				if a+b != 7 && (runtime.GOOS != "windows" || a+b != 6) {
					t.Errorf("%d and %d steps", a, b)
				}
			}
		})
	}
	for i := range 20 {
		// Windows replaces no file that is just being read: this tries again.
		if err := fsutil.WriteAtomic(filepath.Join(dir, "lend.md"), []byte(plan([]string{"L1", "L2"}[i%2])), nil); err != nil {
			t.Error(err)
			break
		}
	}
	wg.Wait()
	waitFor(t, "the last state", func() bool {
		v, err := d.Document(t.Context(), filepath.Join(dir, "loans.md"))
		return err == nil && len(v.Invariants[0].GuardedBy) == 0 && len(v.Invariants[1].GuardedBy) == 7
	})
}

// The document view lists the domains that a plan does not rest on, as kalka
// context does, and none for a file that is no plan.
//
// kalka: kalka.language#other-domains-are-named
func TestOtherDomainsInTheView(t *testing.T) {
	dir := t.TempDir()
	for file, text := range map[string]string{
		"loans.md": "---\nkalka_kind: domain\nkalka_domain: loans\n---\n# Loans\n", "desk.md": "---\nkalka_kind: domain\nkalka_domain: desk\n---\n# The desk\n",
		"plan.md": "---\nkalka_parent: loans\n---\n# Plan\n", "note.md": "# Note\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d, err := OpenProject(dir, Options{ConfigDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"plan.md": "[{{desk The desk  desk} desk.md}]", "loans.md": "[]", "note.md": "[]"} {
		v, err := d.Document(t.Context(), filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(v.OtherDomains); got != want {
			t.Errorf("%s: %s", file, got)
		}
	}
}
