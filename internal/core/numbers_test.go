package core

import (
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/merge"
)

// numbered is a team of three team owners (Marek, Zofia, Lena) and two
// members, all holding version 1 of Ewa's document.
type numbered struct {
	marek, zofia, lena, ewa, olga *node
	id                            string
}

func numberedTeam(t *testing.T) numbered {
	t.Helper()
	old := CatchUpTimeout
	CatchUpTimeout = 0
	t.Cleanup(func() { CatchUpTimeout = old })
	_, ns := teamOfN(t, "marek@parcels.example", "zofia@parcels.example", "lena@parcels.example", "ewa@parcels.example", "olga@parcels.example")
	x := numbered{marek: ns[0], zofia: ns[1], lena: ns[2], ewa: ns[3], olga: ns[4]}
	for _, n := range []*node{x.zofia, x.lena} {
		if _, err := x.marek.d.SetOwner(x.marek.team(), n.email, true); err != nil {
			t.Fatal(err)
		}
	}
	path := x.ewa.writeDomain("parcels-lockers-domain.md")
	x.ewa.release(path, "")
	f, err := x.ewa.d.Store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	x.id = f.Doc.KalkaID()
	meet(ns...)
	return x
}

// meet passes everything along ns and back until all hold the same log,
// documents and versions, and fails when that does not happen.
func meet(ns ...*node) {
	ns[0].w.t.Helper()
	holds := func(n *node) string {
		h := heldOf(n)
		set := n.d.replicaSet(h)
		return strings.Join(h.st.Heads, " ") + " " + digest(set, n.d.snapInventory(h, set))
	}
	for range 4 {
		for i := 1; i < len(ns); i++ {
			ns[i-1].replicate(ns[i])
		}
		for i := len(ns) - 2; i > 0; i-- {
			ns[i].replicate(ns[i-1])
		}
		same := true
		for _, n := range ns[1:] {
			same = same && holds(n) == holds(ns[0])
		}
		if same {
			return
		}
	}
	ns[0].w.t.Fatal("the members' copies stay different")
}

func (x numbered) edit(t *testing.T, n *node, word string) {
	t.Helper()
	p, _ := n.teamFile(x.id)
	editFile(t, n, p, "the lockers at one depot.", "the lockers at one depot. "+word)
	waitStored(t, n, p, word)
	n.release(p, "")
}

func (x numbered) reassign(t *testing.T, by, to *node) ReassignResult {
	t.Helper()
	p, _ := by.teamFile(x.id)
	r, err := by.d.Reassign(p, to.email)
	if err != nil {
		t.Fatalf("%s reassigns to %s: %v", by.email, to.email, err)
	}
	return r
}

// counts checks that every node counts version v, owned by owner, and
// waits for nobody.
func counts(t *testing.T, id, team string, v int64, owner *node, ns ...*node) {
	t.Helper()
	for _, n := range ns {
		_, doc := n.fileIn(t, team, id)
		if doc == nil {
			t.Errorf("%s holds no document", n.email)
			continue
		}
		ch := merge.Releases(entriesOf(doc), id, n.held(t, team).team())
		head, _ := ch.Head()
		if head.Release.Version != v || ch.NextSigner() != owner.email || ch.Pending != nil || ch.Disputed {
			t.Errorf("%s: version %d counts, next by %q, pending %v, disputed %v; want version %d of %s",
				n.email, head.Release.Version, ch.NextSigner(), ch.Pending != nil, ch.Disputed, v, owner.email)
		}
	}
}

// behind is numberedTeam where Zofia gave the document to Olga after
// Ewa's version 3, and Marek has the team log but only version 1.
func behind(t *testing.T) numbered {
	t.Helper()
	x := numberedTeam(t)
	x.edit(t, x.ewa, "EWA2")
	x.edit(t, x.ewa, "EWA3")
	x.ewa.replicate(x.zofia)
	x.reassign(t, x.zofia, x.olga)
	mh, zh := heldOf(x.marek), heldOf(x.zofia)
	if _, err := x.marek.d.mergeOps(mh, missingOps(zh, mh.st.Heads)); err != nil {
		t.Fatal(err)
	}
	return x
}

// A team owner who holds an old version, but knows of a reassignment after
// a later one, can still choose the owner (spec 7.3).
func TestReassignWhileBehind(t *testing.T) {
	x := behind(t)
	if r := x.reassign(t, x.marek, x.zofia); r.After != 3 {
		t.Fatalf("reassigned after version %d", r.After)
	}
	all := []*node{x.marek, x.zofia, x.lena, x.ewa, x.olga}
	meet(all...)
	counts(t, x.id, x.marek.team(), 4, x.zofia, all...)
}

// The documents of a removed member go to the remover, also when the
// remover holds an old version of them (spec 19.5).
func TestRemoveWhileBehind(t *testing.T) {
	x := behind(t)
	pv, err := x.marek.d.RemovalPreview(x.marek.team(), x.olga.email)
	if err != nil || len(pv) != 1 || pv[0].After != 3 {
		t.Fatalf("%+v %v", pv, err)
	}
	if _, err := x.marek.d.Remove(x.marek.team(), x.olga.email); err != nil {
		t.Fatal(err)
	}
	left := []*node{x.marek, x.zofia, x.lena, x.ewa}
	meet(left...)
	counts(t, x.id, x.marek.team(), 4, x.marek, left...)
}

// Versions 2 and 3 stop counting below a reassignment after version 3: the
// new owner's kalka goes on with version 4 by itself, and a team owner can
// choose another owner (spec 7.3).
func TestVoidVersionsBelowReassignment(t *testing.T) {
	x := numberedTeam(t)
	if _, err := x.marek.d.Remove(x.marek.team(), x.zofia.email); err != nil {
		t.Fatal(err)
	}
	// Zofia does not know of the removal yet.
	x.reassign(t, x.zofia, x.olga)
	x.zofia.replicate(x.olga)
	x.edit(t, x.olga, "OLGA3")
	x.olga.replicate(x.lena)
	if r := x.reassign(t, x.lena, x.ewa); r.After != 3 {
		t.Fatalf("reassigned after version %d", r.After)
	}
	left := []*node{x.marek, x.lena, x.ewa, x.olga}
	meet(left...)
	counts(t, x.id, x.marek.team(), 4, x.ewa, left...)

	x.reassign(t, x.marek, x.olga)
	meet(left...)
	counts(t, x.id, x.marek.team(), 5, x.olga, left...)
}

// A document moved in at version 2 whose first version here is disputed
// goes on at version 3 once a team owner has settled it (spec 7.3, 20.7).
func TestDisputedMoveKeepsNumbers(t *testing.T) {
	old := CatchUpTimeout
	CatchUpTimeout = 0
	t.Cleanup(func() { CatchUpTimeout = old })
	x := twoTeams(t)
	_, path := x.lockersIn(t)
	editFile(t, x.ewa, path, "loading bay", "loading bay two")
	waitStored(t, x.ewa, path, "bay two")
	if _, err := x.ewa.d.Release(path, "", nil); err != nil {
		t.Fatal(err)
	}
	r, err := x.ewa.d.Move(path, "library-desk", false)
	if err != nil {
		t.Fatal(err)
	}
	roundIn(t, x.ewa, x.jan, x.lib)
	if _, err := x.jan.d.AcceptTransfer(r.ID, ""); err != nil {
		t.Fatal(err)
	}
	counts(t, r.ID, x.lib, 3, x.jan, x.jan)

	// A copy of Jan's key signs another version 3.
	p, _ := x.jan.fileIn(t, x.lib, r.ID)
	f, err := x.jan.d.Store.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	h := x.jan.held(t, x.lib)
	first, _ := merge.Releases(entriesOf(f.Doc), r.ID, h.team()).Head()
	doc, _ := bp.Parse(f.Raw)
	doc.SetFrontmatter("kalka_issue", "gh:x/y#1")
	if doc, err = doc.Reparse(); err != nil {
		t.Fatal(err)
	}
	e, err := bp.NewRelease(doc, x.jan.email, time.Now(), 3, bp.FollowsOp(first.Release.Follows), false, nil, "", x.jan.d.signerIn(h))
	if err != nil {
		t.Fatal(err)
	}
	doc.AddEntry(e)
	if err := x.jan.d.Store.Update(f, doc); err != nil {
		t.Fatal(err)
	}
	if ch := merge.Releases(entriesOf(doc), r.ID, h.team()); !ch.Disputed || ch.Settled != 2 {
		t.Fatalf("disputed %v, settled %d", ch.Disputed, ch.Settled)
	}

	if _, err := x.jan.d.Reassign(p, x.olga.email); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		roundIn(t, x.jan, x.olga, x.lib)
		roundIn(t, x.olga, x.ewa, x.lib)
		roundIn(t, x.jan, x.ewa, x.lib)
	}
	counts(t, r.ID, x.lib, 3, x.olga, x.jan, x.olga, x.ewa)
}
