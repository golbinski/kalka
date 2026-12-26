package check_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

// Two child plans with no kalka_id are two documents, told apart by their
// files, in the rules, the goal tree and the graph.
func TestChildrenWithNoID(t *testing.T) {
	dir := t.TempDir()
	const epic = "7b1d3f52-6a0e-4c8b-9d47-2f5e8a1c6b90"
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("epic.md", "---\nkalka_id: "+epic+"\n---\n\n# Epic\n\n```goals\ngoal G1: Members renew online\ngoal G2: Members hear of a due date\n```\n")
	child := func(name, title, goal string) {
		write(name, "---\nkalka_parent: "+epic+"\n---\n\n# "+title+"\n\n```goals\ngoal AC1: "+title+" works\n  realizes parent#"+goal+"\n```\n")
	}
	child("a.md", "Renewal page", "G1")
	child("b.md", "Due date notice", "G2")
	read := func(name string) *bp.Document {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		d, err := bp.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	f := docfolder.New(dir)
	o := check.Options{Domains: f.Tree(), Docs: f}

	for _, p := range check.Document(read("epic.md"), o).Problems {
		if p.Rule == "goal-unclaimed" {
			t.Errorf("a goal a child realizes: %s", p.Message)
		}
	}
	tree := check.GoalTree(read("epic.md"), f)
	for i, want := range []string{"Renewal page", "Due date notice"} {
		c := tree[i].Claimants
		if len(c) != 1 || c[0].Title != want || c[0].Repeat || c[0].Doc == "" {
			t.Errorf("%s is realized by %+v, want AC1 of %q", tree[i].ID, c, want)
		}
	}
	g := check.BuildGraph(filepath.Join(dir, "epic.md"), read("epic.md"), check.GraphOptions{Options: o})
	if got, want := cardsOf(g), []string{"plan Epic", "plan Due date notice", "plan Renewal page"}; !slices.Equal(got, want) {
		t.Errorf("cards %q, want %q", got, want)
	}
	links := 0
	for _, e := range g.Edges {
		if e.Kind == check.EdgeRealizes {
			links++
		}
	}
	if links != 2 {
		t.Errorf("%d realizes links, want 2", links)
	}
}
