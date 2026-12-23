package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/merge"
)

// voided is a team where Ewa's version 2 was void for a while: Zofia, a
// team owner, reassigned Ewa's document to Olga without knowing of it, and
// Marek had ended Zofia's ownership without knowing of that. Olga released
// versions of her own, and Ewa has taken them. Marek has met nobody yet.
type voided struct {
	marek, zofia, ewa, olga *node
	id                      string
}

func voidedTeam(t *testing.T) voided {
	t.Helper()
	old := CatchUpTimeout
	CatchUpTimeout = 0
	t.Cleanup(func() { CatchUpTimeout = old })
	_, ns := teamOfN(t, "marek@parcels.example", "zofia@parcels.example", "ewa@parcels.example", "olga@parcels.example")
	x := voided{marek: ns[0], zofia: ns[1], ewa: ns[2], olga: ns[3]}
	if _, err := x.marek.d.SetOwner(x.marek.team(), x.zofia.email, true); err != nil {
		t.Fatal(err)
	}
	path := x.ewa.writeDomain("parcels-lockers-domain.md")
	x.ewa.release(path, "")
	f, err := x.ewa.d.Store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	x.id = f.Doc.KalkaID()
	for _, n := range []*node{x.zofia, x.ewa, x.olga, x.zofia} {
		x.marek.replicate(n)
	}

	x.edit(t, x.ewa, "EWA2")
	x.ewa.release(path, "")
	if _, err := x.marek.d.SetOwner(x.marek.team(), x.zofia.email, false); err != nil {
		t.Fatal(err)
	}
	zp, _ := x.zofia.teamFile(x.id)
	if _, err := x.zofia.d.Reassign(zp, x.olga.email); err != nil {
		t.Fatal(err)
	}
	x.zofia.replicate(x.olga)
	x.edit(t, x.olga, "OLGA3")
	op, _ := x.olga.teamFile(x.id)
	x.olga.release(op, "")
	x.olga.replicate(x.ewa)
	if !x.shows(t, x.ewa, "OLGA3") || x.official(t, x.ewa) != 3 {
		t.Fatal("ewa has not taken olga's version 3")
	}
	return x
}

// edit adds a word to the text n's file shows.
func (x voided) edit(t *testing.T, n *node, word string) {
	t.Helper()
	p, _ := n.teamFile(x.id)
	editFile(t, n, p, "the lockers at one depot.", "the lockers at one depot. "+word)
	waitStored(t, n, p, word)
}

func (x voided) shows(t *testing.T, n *node, word string) bool {
	t.Helper()
	_, doc := n.teamFile(x.id)
	return strings.Contains(doc.Body(), word)
}

func (x voided) official(t *testing.T, n *node) int64 {
	t.Helper()
	_, doc := n.teamFile(x.id)
	head, _ := merge.Releases(entriesOf(doc), x.id, heldOf(n).team()).Head()
	return head.Release.Version
}

func (x voided) syncAll() {
	ns := []*node{x.marek, x.zofia, x.ewa, x.olga}
	for range 2 {
		for i, a := range ns {
			for _, b := range ns[i+1:] {
				a.replicate(b)
			}
		}
	}
}

// A version that counts again is shown by everyone, and unreleased edits
// made on the version that counted meanwhile are kept in the trash (spec
// 6.19, 7.5).
func TestVersionCountsAgain(t *testing.T) {
	x := voidedTeam(t)
	x.edit(t, x.olga, "UNRELEASED")
	x.syncAll()
	for _, n := range []*node{x.marek, x.zofia, x.ewa, x.olga} {
		p, doc := n.teamFile(x.id)
		if v := x.official(t, n); v != 2 || !x.shows(t, n, "EWA2") || doc.Owner() != x.ewa.email {
			t.Errorf("%s: version %d counts, the file is %s's:\n%s", n.email, v, doc.Owner(), doc.Body())
		}
		if ts := n.d.teamDocState(p, doc); ts.TextMissing || ts.Unrel {
			t.Errorf("%s: state %+v", n.email, ts)
		}
		if got := n.d.Store.Snapshots(p); !slices.Equal(got, []int64{1, 2}) {
			t.Errorf("%s keeps versions %v", n.email, got)
		}
	}
	copies, _ := filepath.Glob(filepath.Join(trashDir(heldOf(x.olga)), "*.displaced-*.md"))
	if len(copies) != 1 {
		t.Fatalf("olga's displaced copies: %v", copies)
	}
	if raw, _ := os.ReadFile(copies[0]); !strings.Contains(string(raw), "UNRELEASED") {
		t.Fatal("olga's unreleased edits are not in the trash")
	}
	// Olga's version is still set aside; a deletion adds the others.
	if !aside(heldOf(x.olga)).Has(x.id) {
		t.Fatal("olga's own version was not set aside")
	}
	plans := x.ewa.d.snaps(heldOf(x.ewa)).Plans(x.id)
	p, _ := x.ewa.teamFile(x.id)
	if err := x.ewa.d.Delete(p); err != nil {
		t.Fatal(err)
	}
	x.ewa.replicate(x.olga)
	for _, n := range []*node{x.ewa, x.olga} {
		h := heldOf(n)
		for v, plan := range plans {
			if _, ok := aside(h).Get(x.id, plan); !ok {
				t.Errorf("%s did not set aside version %d of the deleted document", n.email, v)
			}
		}
		if left := n.d.snaps(h).Versions(x.id); len(left) != 0 || len(plans) != 2 {
			t.Errorf("%s still keeps versions %v of %d", n.email, left, len(plans))
		}
	}
}

// Nothing is released over a version whose text nobody here has; a team
// owner's choice of an owner, the same one too, is the way on (spec 7.3).
func TestLatestTextMissing(t *testing.T) {
	x := voidedTeam(t)
	if err := os.RemoveAll(filepath.Join(aside(heldOf(x.ewa)).Dir, x.id)); err != nil {
		t.Fatal(err)
	}
	x.syncAll()
	p, doc := x.ewa.teamFile(x.id)
	if ts := x.ewa.d.teamDocState(p, doc); ts.Version != 2 || !ts.TextMissing {
		t.Fatalf("state %+v", ts)
	}
	if _, err := x.ewa.d.Release(p, "", nil); KindOf(err) != KindTextMissing {
		t.Fatalf("released over the missing text: %v", err)
	}
	mp, _ := x.marek.teamFile(x.id)
	if _, err := x.marek.d.Reassign(mp, x.ewa.email); err != nil {
		t.Fatal(err)
	}
	x.marek.replicate(x.ewa)
	if v := x.official(t, x.ewa); v != 2 {
		t.Fatalf("ewa's kalka released version %d by itself", v)
	}
	r, err := x.ewa.d.Release(p, "", nil)
	if err != nil || r.Version != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	x.ewa.replicate(x.marek)
	if v := x.official(t, x.marek); v != 3 {
		t.Fatalf("marek counts version %d", v)
	}
}
