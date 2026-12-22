package merge

import (
	"strconv"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// showing is d's log under another plan whose kalka_version is v.
func showing(t *testing.T, d *bp.Document, owner, body string, v int64) *bp.Document {
	t.Helper()
	raw := string(withPlan(t, d, owner, body).Bytes())
	p, err := bp.Parse([]byte(strings.Replace(raw, "kalka_team:", "kalka_version: "+strconv.FormatInt(v, 10)+"\nkalka_team:", 1)))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// What the file shows when the versions that count change (spec 7.5).
// Ewa released 1 and 2; Dana, on a reassignment after 1, another 2 and a 3.
func TestGivesWay(t *testing.T) {
	ewa, dana := members[0], members[1]
	op := anchor(dana, 1)
	one := release(t, planDoc(t, ewa, "One."), ewa, 1, false, tt0)
	ewa2 := release(t, withPlan(t, one, ewa, "Ewa's two."), ewa, 2, false, tt0.Add(time.Hour))
	dana2 := releaseOn(t, withPlan(t, ewa2, dana, "Dana's two."), dana, 2, op.Op, false, tt0.Add(2*time.Hour))
	all := release(t, withPlan(t, dana2, dana, "Dana's three."), dana, 3, false, tt0.Add(3*time.Hour))

	without, with := newFakeTeam(), newFakeTeam()
	with.anchors[tkid] = []Anchor{op}
	pending := newFakeTeam()
	pending.anchors[tkid] = []Anchor{anchor(dana, 2)}

	for _, c := range []struct {
		name                  string
		doc                   *bp.Document
		team                  Team
		kept, arrived, really int64 // 1: gives way; really is the version that counts
	}{
		{"the latest version", withPlan(t, all, ewa, "Ewa's two."), without, 0, 0, 2},
		{"a void version", all, without, 1, 1, 2},
		{"an earlier version", withPlan(t, all, ewa, "One."), without, 1, 1, 2},
		{"edits on the latest version", showing(t, ewa2, ewa, "Edited.", 2), without, 0, 0, 2},
		{"edits on a void version of the same number", showing(t, all, dana, "Edited.", 2), without, 0, 1, 2},
		{"edits on a void later version", showing(t, all, dana, "Edited.", 3), without, 1, 1, 2},
		{"edits on an earlier version", showing(t, all, ewa, "Edited.", 1), without, 0, 1, 2},
		{"edits with a version nobody released", showing(t, all, ewa, "Edited.", 99), without, 0, 0, 2},
		{"a voided version once the new owner released", withPlan(t, all, ewa, "Ewa's two."), with, 1, 1, 3},
		{"a void version while a new owner is awaited", all, pending, 0, 1, 2},
	} {
		ch := Releases(entries(c.doc), tkid, c.team)
		if head, _ := ch.Head(); head.Release.Version != c.really {
			t.Errorf("%s: version %d counts, want %d (%v)", c.name, head.Release.Version, c.really, ch.Void)
		}
		if got := GivesWay(c.doc, ch, false); got != (c.kept == 1) {
			t.Errorf("%s: gives way %v", c.name, got)
		}
		if got := GivesWay(c.doc, ch, true); got != (c.arrived == 1) {
			t.Errorf("%s: gives way %v when the text has just come", c.name, got)
		}
	}
}
