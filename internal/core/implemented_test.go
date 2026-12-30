package core

import (
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// The mark is about the approved text: refused without approval and with
// edits, released as a version, undone, and gone when the body changes. The
// file moves with it, on each member's machine.
//
// kalka: kalka.documents#implemented-is-approved, kalka#one-owner
func TestImplemented(t *testing.T) {
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	depot, courier := ns[0], ns[1]
	courier.write("redelivery.md", issueDoc)
	waitIndexed(t, courier, 1)
	id := courier.share("redelivery.md", depot)
	path := func() string { return must(courier.teamFile(id)) }
	folder := func(n *node) string {
		rel, err := filepath.Rel(n.held(t, n.d.teamDirs()[0].Team).dir.Dir, must(n.teamFile(id)))
		if err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(filepath.Dir(rel))
	}
	marked := func(n *node) bool {
		_, ok := n.teamDoc(id).Implemented()
		return ok
	}

	if _, err := courier.d.Implement(path(), true); err == nil || !strings.Contains(err.Error(), "approve it first") {
		t.Fatalf("a draft was marked: %v", err)
	}
	if _, err := courier.d.Approve(path(), "", nil); err != nil {
		t.Fatal(err)
	}
	courier.replicate(depot)
	if _, err := depot.d.Implement(must(depot.teamFile(id)), true); KindOf(err) != KindNotOwner {
		t.Fatalf("a member marked it: %v", err)
	}
	courier.edit("redelivery.md", "the next day", "the same evening")
	if _, err := courier.d.Implement(path(), true); err == nil || !strings.Contains(err.Error(), "not released") {
		t.Fatalf("marked over edits: %v", err)
	}
	courier.edit("redelivery.md", "the same evening", "the next day")

	// Marked: the next version, still approved, in implemented/ everywhere.
	if _, err := courier.d.Implement(path(), true); err != nil {
		t.Fatal(err)
	}
	if v := courier.head(id).Release.Version; v != 2 || !marked(courier) || approvalText(t, courier, id) != "approved v1" {
		t.Fatalf("marked: v%d, %v, %q", v, marked(courier), approvalText(t, courier, id))
	}
	if _, err := courier.d.Implement(path(), true); err == nil {
		t.Fatal("marked twice")
	}
	courier.replicate(depot)
	if folder(courier) != "implemented" || folder(depot) != "implemented" || !marked(depot) {
		t.Fatalf("folders: %s, %s", folder(courier), folder(depot))
	}

	// Archived it is archived, whatever else it is, and comes back.
	if err := courier.d.Archive(path(), true); err != nil || folder(courier) != "archive" {
		t.Fatalf("archived: %v, in %s", err, folder(courier))
	}
	if err := courier.d.Archive(path(), false); err != nil || folder(courier) != "implemented" {
		t.Fatalf("unarchived: %v, in %s", err, folder(courier))
	}

	// Undone, and back at the root here and there.
	if _, err := courier.d.Implement(path(), false); err != nil {
		t.Fatal(err)
	}
	courier.replicate(depot)
	if marked(courier) || folder(courier) != "." || folder(depot) != "." {
		t.Fatalf("undone: %v, %s, %s", marked(courier), folder(courier), folder(depot))
	}

	// A change of the body is announced, and ends the mark.
	if _, err := courier.d.Implement(path(), true); err != nil {
		t.Fatal(err)
	}
	view := func() DocView {
		v, err := courier.d.Document(t.Context(), path())
		if err != nil {
			t.Fatal(err)
		}
		return *v
	}
	if v := view(); v.Implemented == "" || v.MarkEnds {
		t.Fatalf("marked: %q %v", v.Implemented, v.MarkEnds)
	}
	courier.follow("redelivery.md", path())
	courier.edit("redelivery.md", "the next day", "the same evening")
	if v := view(); !v.MarkEnds {
		t.Fatal("not announced")
	}
	r, err := courier.d.Release(path(), "", nil)
	if err != nil || !r.MarkEnded || marked(courier) || r.Path != path() || folder(courier) != "." {
		t.Fatalf("released: %+v %v, marked %v, in %s", r, err, marked(courier), folder(courier))
	}
	courier.replicate(depot)
	if marked(depot) || folder(depot) != "." {
		t.Fatalf("depot: %v in %s", marked(depot), folder(depot))
	}
}

// A team owner marks a teammate's plan by taking it over; a domain has no mark.
func TestImplementedTakenOver(t *testing.T) {
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	depot, courier := ns[0], ns[1]
	courier.write("redelivery.md", issueDoc)
	waitIndexed(t, courier, 1)
	id := courier.share("redelivery.md", depot)
	if _, err := courier.d.Approve(must(courier.teamFile(id)), "", nil); err != nil {
		t.Fatal(err)
	}
	courier.replicate(depot)
	if _, err := depot.d.TakeOverImplement(must(depot.teamFile(id)), true); err != nil {
		t.Fatal(err)
	}
	if _, ok := depot.teamDoc(id).Implemented(); !ok || !bp.SameEmail(depot.teamDoc(id).Owner(), depot.email) {
		t.Fatalf("not marked: %s", depot.teamDoc(id).Bytes())
	}
	depot.write("delivery.md", "---\nkalka_kind: domain\nkalka_domain: delivery\n---\n# Delivery\n")
	if _, err := depot.d.Implement(depot.path("delivery.md"), true); err == nil {
		t.Fatal("a domain document was marked")
	}
}
