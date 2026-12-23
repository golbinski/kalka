package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/merge"
)

// away is numberedTeam where Marek and Lena are away while Ewa releases
// version 2 and Olga comments on it.
func away(t *testing.T) numbered {
	t.Helper()
	x := numberedTeam(t)
	x.edit(t, x.ewa, "EWA2")
	x.meetHere()
	p, _ := x.olga.teamFile(x.id)
	if _, err := x.olga.d.AddEntry(EntryRequest{Path: p, Kind: bp.KindComment, Anchor: "glossary", Body: "Number the lockers."}); err != nil {
		t.Fatal(err)
	}
	x.meetHere()
	return x
}

func (x numbered) meetHere() { meet(x.zofia, x.ewa, x.olga) }

func (x numbered) delete(t *testing.T, n *node) {
	t.Helper()
	p, _ := n.teamFile(x.id)
	if err := n.d.Delete(p); err != nil {
		t.Fatal(err)
	}
}

// back checks that every node shows Ewa's version 2 text with Olga's
// comment, that no tombstone is left, and which versions are kept.
func (x numbered) back(t *testing.T, ns ...*node) {
	t.Helper()
	for _, n := range ns {
		p, doc := n.fileIn(t, n.team(), x.id)
		if doc == nil {
			t.Errorf("%s: no file", n.email)
			continue
		}
		comments := 0
		for _, e := range entriesOf(doc) {
			if e.Kind == bp.KindComment {
				comments++
			}
		}
		if !strings.Contains(doc.Body(), "EWA2") || comments != 1 || n.d.teamDocState(p, doc).TextMissing {
			t.Errorf("%s: %d comments, the text\n%s", n.email, comments, doc.Body())
		}
		if _, err := os.Stat(filepath.Join(tombDir(heldOf(n)), x.id+".md")); err == nil {
			t.Errorf("%s still holds the tombstone", n.email)
		}
	}
}

func (x numbered) gone(t *testing.T, ns ...*node) {
	t.Helper()
	for _, n := range ns {
		if p, _ := n.fileIn(t, n.team(), x.id); p != "" {
			t.Errorf("%s still shows the document", n.email)
		}
		if td := n.d.replicaSet(heldOf(n))[x.id]; !td.tomb {
			t.Errorf("%s holds no tombstone that counts", n.email)
		}
		if _, last := lastCopy(heldOf(n), x.id); last == nil {
			t.Errorf("%s has no last copy", n.email)
		}
	}
}

// Olga deletes the document on a reassignment that is then discarded: it
// is back with the version that counts and the review log, although the
// only member who kept the file holds an old version (spec 20.6).
func TestDeletionOnDiscardedReassignment(t *testing.T) {
	x := away(t)
	if _, err := x.marek.d.SetOwner(x.marek.team(), x.zofia.email, false); err != nil {
		t.Fatal(err)
	}
	x.reassign(t, x.zofia, x.olga)
	x.zofia.replicate(x.olga)
	x.edit(t, x.olga, "OLGA4") // over Ewa's text, which only the kept versions have then
	x.delete(t, x.olga)
	x.meetHere()
	x.gone(t, x.zofia, x.ewa, x.olga)

	heard := noticesOf(t, x.ewa)
	all := []*node{x.marek, x.zofia, x.lena, x.ewa, x.olga}
	meet(all...)
	x.back(t, all...)
	counts(t, x.id, x.marek.team(), 2, x.ewa, all...)
	if got := noticesOfKind(heard(), NoticeRevived); len(got) != 1 || !strings.Contains(got[0].Message, x.olga.email) {
		t.Errorf("ewa's notices: %+v", got)
	}
	x.edit(t, x.ewa, "EWA3")
	meet(all...)
	counts(t, x.id, x.marek.team(), 3, x.ewa, all...)
}

// Zofia reassigns the document without knowing that Ewa deleted it: it is
// back with its log. When her reassignment is discarded, the deletion
// counts again, and the document is gone again.
func TestDeletionCountsAgain(t *testing.T) {
	x := away(t)
	if _, err := x.marek.d.SetOwner(x.marek.team(), x.zofia.email, false); err != nil {
		t.Fatal(err)
	}
	x.delete(t, x.ewa)
	x.ewa.replicate(x.olga)
	x.gone(t, x.ewa, x.olga)
	x.reassign(t, x.zofia, x.olga)
	x.meetHere()
	x.back(t, x.zofia, x.ewa, x.olga)
	counts(t, x.id, x.marek.team(), 3, x.olga, x.zofia, x.ewa, x.olga)

	all := []*node{x.marek, x.zofia, x.lena, x.ewa, x.olga}
	meet(all...)
	x.gone(t, all...)
}

// A second version 3 signed with a copy of Ewa's key disputes the
// deletion: everyone shows the document as disputed, also those who held
// only the tombstone, and a team owner settles it.
func TestDisputedDeletion(t *testing.T) {
	x := away(t)
	x.delete(t, x.ewa)
	x.ewa.replicate(x.olga)
	x.gone(t, x.ewa, x.olga)

	p, _ := x.zofia.teamFile(x.id)
	f, err := x.zofia.d.Store.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	h := heldOf(x.ewa)
	doc, _ := bp.Parse(f.Raw)
	ch := merge.Releases(entriesOf(doc), x.id, h.team())
	doc.SetFrontmatter("kalka_issue", "gh:x/y#1")
	if doc, err = doc.Reparse(); err != nil {
		t.Fatal(err)
	}
	e, err := bp.NewRelease(doc, x.ewa.email, time.Now(), 3, ch.Follows(), false, nil, "", x.ewa.d.signerIn(h))
	if err != nil {
		t.Fatal(err)
	}
	doc.AddEntry(e)
	if err := x.zofia.d.Store.Update(f, doc); err != nil {
		t.Fatal(err)
	}
	x.meetHere()
	x.back(t, x.zofia, x.ewa, x.olga)
	for _, n := range []*node{x.zofia, x.ewa, x.olga} {
		if _, doc := n.teamFile(x.id); !merge.Releases(entriesOf(doc), x.id, heldOf(n).team()).Disputed {
			t.Errorf("%s: not disputed", n.email)
		}
	}
	x.reassign(t, x.zofia, x.ewa)
	x.meetHere()
	counts(t, x.id, x.marek.team(), 3, x.ewa, x.zofia, x.ewa, x.olga)
}

// Ewa deletes the document; Zofia, not knowing, gives it to Olga, who
// releases versions 2 and 3; Lena takes it over after version 3. When
// Zofia's reassignment is discarded, Ewa's deletion follows version 1
// again, and Lena's later reassignment overrules it (spec 20.4).
func TestLaterReassignmentOverrulesDeletion(t *testing.T) {
	x := numberedTeam(t)
	if _, err := x.marek.d.SetOwner(x.marek.team(), x.zofia.email, false); err != nil {
		t.Fatal(err)
	}
	x.delete(t, x.ewa)
	x.reassign(t, x.zofia, x.olga)
	x.zofia.replicate(x.olga)
	x.edit(t, x.olga, "OLGA3")
	x.olga.replicate(x.lena)

	// Lena gives it to Ewa, who is awaited while everyone learns of the
	// discarded reassignment.
	x.reassign(t, x.lena, x.ewa)
	x.marek.replicate(x.lena)
	if _, doc := x.lena.teamFile(x.id); doc == nil {
		t.Fatal("the document is gone while its new owner is awaited")
	}
	all := []*node{x.marek, x.zofia, x.lena, x.ewa, x.olga}
	meet(all...)
	counts(t, x.id, x.marek.team(), 4, x.ewa, all...)
	for _, n := range all {
		if _, doc := n.teamFile(x.id); doc == nil {
			t.Errorf("%s has no file", n.email)
		} else if r, _, ok := doc.FileRelease(); !ok || r.Version != 4 || r.Deleted {
			t.Errorf("%s: kalka check reads version %d, deleted %v", n.email, r.Version, r.Deleted)
		}
	}
}
