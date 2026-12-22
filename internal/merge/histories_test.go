package merge

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// history is one random history of a document among four members who all
// follow the rules: they release what is theirs, hand it over, reassign it
// after the version they hold, and replicate in any order.
type history struct {
	ops   []historyOp
	views []map[int]bool // the operations each member holds
	docs  []*bp.Document
	log   strings.Builder
}

// historyOp is a reassignment; saw are the operations its signer held.
type historyOp struct {
	anchor Anchor
	saw    map[int]bool
}

// team is the team as a member holding the operations v sees it: a
// cut-off below one its signer saw is stale, and of those at one cut-off
// the last counts (docs/teamlog.md, rule 8).
func (h *history) team(v map[int]bool) *fakeTeam {
	by := map[int64]Anchor{}
	for i, o := range h.ops {
		stale := false
		for j := range o.saw {
			stale = stale || h.ops[j].anchor.After > o.anchor.After
		}
		if v[i] && !stale {
			by[o.anchor.After] = o.anchor
		}
	}
	f := newFakeTeam()
	for _, a := range by {
		f.anchors[tkid] = append(f.anchors[tkid], a)
	}
	slices.SortFunc(f.anchors[tkid], func(a, b Anchor) int { return int(a.After - b.After) })
	return f
}

func newHistory(t *testing.T, seed int64, steps int) *history {
	rng := rand.New(rand.NewSource(seed))
	base := release(t, planDoc(t, members[0], "First."), members[0], 1, false, tt0)
	h := &history{docs: []*bp.Document{base, base, base, base}}
	for range members {
		h.views = append(h.views, map[int]bool{})
	}
	for step := range steps {
		at := tt0.Add(time.Duration(step+1) * time.Minute)
		i := rng.Intn(len(members))
		me, team := members[i], h.team(h.views[i])
		ch := Releases(entries(h.docs[i]), tkid, team)
		head, ok := ch.Head()
		switch k := rng.Intn(10); {
		case k < 5: // release, when it is this member's to make
			if !ok || ch.NextSigner() != me {
				continue
			}
			v := head.Release.Version + 1
			if p := ch.Pending; p != nil {
				if head.Release.Version < p.After {
					continue // the releases up to the cut-off are not here yet
				}
				v = p.After + 1
			}
			next := me
			if rng.Intn(3) == 0 {
				next = members[rng.Intn(len(members))]
			}
			h.docs[i] = releaseOn(t, withPlan(t, h.docs[i], next, fmt.Sprintf("Text %d.", step)), me, v, ch.Follows(), false, at)
			fmt.Fprintf(&h.log, "%s releases v%d for %s\n", me, v, next)
		case k == 5: // reassign
			to := members[rng.Intn(len(members))]
			if !ok || to == ch.NextSigner() {
				continue
			}
			saw := map[int]bool{}
			for j := range h.views[i] {
				saw[j] = true
			}
			a := Anchor{Owner: to, After: head.Release.Version, Op: fmt.Sprintf("%x", sha256.Sum256(fmt.Append(nil, len(h.ops))))}
			h.views[i][len(h.ops)] = true
			h.ops = append(h.ops, historyOp{a, saw})
			fmt.Fprintf(&h.log, "%s reassigns to %s after v%d\n", me, to, a.After)
		default: // replicate from another: the log, then the document
			j := rng.Intn(len(members))
			for o := range h.views[j] {
				h.views[i][o] = true
			}
			h.docs[i] = mustTeam(t, h.docs[i], h.docs[j], h.team(h.views[i])).Doc
			fmt.Fprintf(&h.log, "%s takes from %s\n", me, members[j])
		}
	}
	return h
}

// settle gives everyone everything.
func (h *history) settle(t *testing.T, team Team) {
	for range 2 {
		for i := range h.docs {
			for j := range h.docs {
				if i != j {
					h.docs[i] = mustTeam(t, h.docs[i], h.docs[j], team).Doc
				}
			}
		}
	}
}

// Once everyone holds everything, all members of an honest team count the
// same releases, nobody is disputed, and everyone shows the text of the
// head if any member's file still does: a release can be void for a while
// and count again once more of the log is known, and its text may be
// replaced in between. KALKA_HISTORIES sets how many histories are tried.
func TestHistoriesWithReassignments(t *testing.T) {
	n := 60
	if s := os.Getenv("KALKA_HISTORIES"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	const parts = 3
	for part := range parts {
		t.Run(strconv.Itoa(part), func(t *testing.T) {
			t.Parallel()
			gone := 0
			defer func() { t.Logf("%d histories end with the head's text in nobody's file", gone) }()
			for seed := part; seed < n; seed += parts {
				h := newHistory(t, int64(seed), 16)
				all := map[int]bool{}
				for i := range h.ops {
					all[i] = true
				}
				team := h.team(all)
				h.settle(t, team)
				want, held := "", 0
				for i, d := range h.docs {
					ch := Releases(entries(d), tkid, team)
					head, ok := ch.Head()
					got := fmt.Sprintf("next %s:", ch.NextSigner())
					for _, l := range ch.Releases {
						got += fmt.Sprintf(" v%d %s", l.Release.Version, l.Entry.ID)
					}
					if i == 0 {
						want = got
					}
					if !ok || ch.Disputed || got != want {
						t.Fatalf("seed %d, %s: disputed %v\n%s\n%s\n%s", seed, members[i], ch.Disputed, got, want, h.log.String())
					}
					if d.PlanHash() == head.Release.Plan {
						held++
					}
				}
				if held != len(h.docs) {
					gone++
				}
				if held != 0 && held != len(h.docs) {
					t.Fatalf("seed %d: %d of %d members show the head\n%s", seed, held, len(h.docs), h.log.String())
				}
			}
		})
	}
}
