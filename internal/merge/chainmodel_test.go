package merge

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// A second implementation of docs/release-model.md, written from the
// document and not from the program, and random histories to compare them.

type mBase struct {
	id    string // what a release made on it names
	owner string
}

type mRelease struct {
	mBase
	v       int64
	by, on  string
	text    string
	deleted bool
	entry   *bp.Entry
}

type mAnchor struct {
	mBase
	cut int64
}

type mChain struct {
	counts   map[int64][]mRelease
	disputed bool
	pending  *mAnchor
	settled  int64
	latest   *mRelease
}

func modelChain(rs []mRelease, as []mAnchor) mChain {
	c := mChain{counts: map[int64][]mRelease{}}
	top := int64(0)
	for _, r := range rs {
		top = max(top, r.v)
	}
	at := map[int64]*mAnchor{}
	for i, a := range as {
		at[a.cut], top = &as[i], max(top, a.cut+1)
		c.settled = max(c.settled, a.cut)
	}
	overruled := func(r mRelease) bool {
		return r.deleted && slices.ContainsFunc(as, func(a mAnchor) bool { return a.cut >= r.v })
	}
	ended := func(v int64) bool {
		for x := int64(1); x < v; x++ {
			for _, r := range c.counts[x] {
				if r.deleted {
					return true
				}
			}
		}
		return false
	}
	disputes := map[int64]bool{}
	for v := int64(1); v <= top; v++ {
		var cand []mRelease
		for _, r := range rs {
			ok := false
			switch a := at[v-1]; {
			case r.v != v || ended(v):
			case a != nil:
				ok = r.on == a.id && r.by == a.owner
			case v == 1:
				ok = r.on == "" && r.by == r.owner
			default:
				for _, p := range c.counts[v-1] {
					ok = ok || r.on == p.id && r.by == p.owner
				}
			}
			if ok {
				cand = append(cand, r)
			}
		}
		for _, r := range cand {
			disputes[v] = disputes[v] || r.text != cand[0].text || r.owner != cand[0].owner || r.deleted != cand[0].deleted
		}
		if len(cand) > 0 && !disputes[v] && !overruled(cand[0]) {
			c.counts[v] = cand
			c.latest = &cand[0]
			c.settled = max(c.settled, v)
		}
	}
	var last *mAnchor
	for i, a := range as {
		if last == nil || a.cut > last.cut {
			last = &as[i]
		}
	}
	for v := range disputes {
		c.disputed = c.disputed || disputes[v] && (last == nil || v > last.cut)
	}
	if last != nil && !c.disputed && len(c.counts[last.cut+1]) == 0 {
		c.pending = last
	}
	return c
}

// next is who may release, on what, and as which version.
func (c mChain) next() (mBase, int64) {
	switch {
	case c.pending != nil:
		return c.pending.mBase, c.pending.cut + 1
	case c.disputed || c.latest == nil || c.latest.deleted:
		return mBase{}, 0
	}
	return c.latest.mBase, c.latest.v + 1
}

// lifeOp is an operation of the team log about the document, or the
// demotion of a team owner, which discards what they signed unseen by it.
type lifeOp struct {
	by     string
	anchor Anchor
	demote string
	saw    map[int]bool
}

// life is a random history of one document: four members release, hand
// over, approve, delete, reassign and demote, each from what they know.
type life struct {
	ops      []lifeOp
	entries  []*bp.Entry
	knowsOp  []map[int]bool
	knowsEnt []map[int]bool
	accepted *Acceptance
	log      strings.Builder
}

// team is the team as someone who holds the operations v sees it, by the
// rules 2 and 8 of docs/teamlog.md.
func (l *life) team(v map[int]bool) *fakeTeam {
	counts := func(i int) bool {
		for j := range v {
			if d := l.ops[j]; d.demote != "" && d.demote == l.ops[i].by && !d.saw[i] {
				return false
			}
		}
		return true
	}
	by := map[int64]Anchor{}
	for _, i := range slices.Sorted(maps.Keys(v)) {
		o := l.ops[i]
		if o.demote != "" || !counts(i) {
			continue
		}
		stale := false
		for j := range o.saw {
			q := l.ops[j]
			stale = stale || q.demote == "" && q.anchor.After > o.anchor.After && counts(j)
		}
		if !stale {
			by[o.anchor.After] = o.anchor
		}
	}
	f := newFakeTeam()
	f.anchors[tkid] = slices.SortedFunc(maps.Values(by), func(a, b Anchor) int { return cmp.Compare(a.After, b.After) })
	if l.accepted != nil {
		f.accepted[tkid] = *l.accepted
	}
	return f
}

func (l *life) isOwner(v map[int]bool, who string) bool {
	for i := range v {
		if l.ops[i].demote == who {
			return false
		}
	}
	return true
}

func (l *life) known(v map[int]bool) []*bp.Entry {
	var out []*bp.Entry
	for i := range v {
		out = append(out, l.entries[i])
	}
	slices.SortFunc(out, func(a, b *bp.Entry) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// compare checks the program against the model on one member's knowledge.
func (l *life) compare(es []*bp.Entry, team *fakeTeam) (ReleaseChain, mChain, error) {
	var rs []mRelease
	moved := int64(0)
	for _, e := range es {
		if r, ok := e.Release(); ok {
			rs = append(rs, mRelease{mBase: mBase{e.ID, r.Owner}, v: r.Version, by: e.Author, on: r.Follows, text: r.Plan, deleted: r.Deleted, entry: e})
		}
		if tr, ok := e.Transfer(); ok && tr.Mode == bp.ModeMove {
			moved = tr.Version
		}
	}
	at := map[int64]mAnchor{}
	for _, a := range team.Anchors(tkid) {
		if a.Transfer != "" {
			a.After = moved
		}
		at[a.After] = mAnchor{mBase{bp.FollowsOp(a.Op), a.Owner}, a.After}
	}
	ch, m := Releases(es, tkid, team), modelChain(rs, slices.Collect(maps.Values(at)))
	want, got := []string{}, []string{}
	for v, same := range m.counts {
		ids := []string{}
		for _, r := range same {
			ids = append(ids, r.id)
		}
		want = append(want, fmt.Sprint(v, " ", slices.Min(ids)))
	}
	for _, r := range ch.Releases {
		got = append(got, fmt.Sprint(r.Release.Version, " ", r.Entry.ID))
	}
	slices.Sort(want)
	slices.Sort(got)
	on, _ := m.next()
	want = append(want, fmt.Sprint(m.disputed, m.pending != nil, m.settled, on.owner))
	got = append(got, fmt.Sprint(ch.Disputed, ch.Pending != nil, ch.Settled, ch.NextSigner()))
	if m.pending != nil && ch.Follows() != on.id {
		got = append(got, "follows "+ch.Follows())
	}
	// The approval that applies (section 4 of the model).
	var counting []*bp.Entry
	for _, r := range ch.Releases {
		counting = append(counting, r.Entry)
	}
	want = append(want, m.approval(es))
	got = append(got, bp.ApprovalOf(counting, es).Text())
	if !slices.Equal(want, got) {
		return ch, m, fmt.Errorf("the model says %q\nthe program %q", want, got)
	}
	return ch, m, nil
}

func (c mChain) approval(es []*bp.Entry) string {
	if c.latest != nil && c.latest.deleted {
		return ""
	}
	best := int64(0)
	for _, e := range es {
		a, ok := e.Approved()
		if !ok {
			continue
		}
		if rs := c.counts[a.Version]; len(rs) > 0 && rs[0].text == a.Plan && rs[0].owner == e.Author {
			best = max(best, a.Version)
		}
	}
	switch {
	case best == 0:
		return "draft"
	case c.latest.entry.Rev == c.counts[best][0].entry.Rev:
		return fmt.Sprintf("approved v%d", best)
	}
	return fmt.Sprintf("changed since approved v%d", best)
}

// newLife plays one history. With hostile set, releases are also signed
// out of turn, twice for one version, or on something else. It counts what
// happened in seen.
func newLife(t *testing.T, seed int64, steps int, hostile bool, seen map[string]int) (*life, error) {
	rng := rand.New(rand.NewSource(seed))
	l := &life{}
	for range members {
		l.knowsOp, l.knowsEnt = append(l.knowsOp, map[int]bool{}), append(l.knowsEnt, map[int]bool{})
	}
	know := func(i int, e *bp.Entry) {
		l.knowsEnt[i][len(l.entries)] = true
		l.entries = append(l.entries, e)
	}
	sign := func(i int, v int64, on, owner, body string, deleted bool, at time.Time) {
		e, err := bp.NewRelease(planDoc(t, owner, body), members[i], at, v, bp.FollowsOp(on), deleted, nil, "", sgn(members[i]))
		if err != nil {
			t.Fatal(err)
		}
		know(i, e)
		fmt.Fprintf(&l.log, "%s releases v%d for %s, deleted %v (%.6s on %.6s)\n", members[i], v, owner, deleted, e.ID, on)
	}
	if rng.Intn(3) == 0 { // moved in at version 1 to 3
		n := int64(rng.Intn(3) + 1)
		hash := strings.Repeat("ab", 32)
		e, err := bp.NewTransfer(planDoc(t, members[0], "First."), members[0], tt0, bp.Transfer{Mode: bp.ModeMove, FromTeam: "ops", FromID: tkid,
			Source: hash, ToTeam: "parcels", To: hash, Plan: hash, History: hash, Version: n}, sgn(members[0]))
		if err != nil {
			t.Fatal(err)
		}
		l.accepted = &Acceptance{Transfer: e.Digest(), By: members[0], Owner: members[0]}
		l.ops = append(l.ops, lifeOp{anchor: Anchor{Owner: members[0], Transfer: e.Digest(), Op: fmt.Sprintf("%x", sha256.Sum256([]byte("accept")))}})
		l.knowsOp[0][0] = true
		know(0, e)
		seen["moved"]++
	} else {
		sign(0, 1, "", members[0], "First.", false, tt0)
	}
	for i := range members {
		maps.Copy(l.knowsOp[i], l.knowsOp[0])
		maps.Copy(l.knowsEnt[i], l.knowsEnt[0])
	}
	for step := range steps {
		at := tt0.Add(time.Duration(step+1) * time.Minute)
		i := rng.Intn(len(members))
		me, team, es := members[i], l.team(l.knowsOp[i]), l.known(l.knowsEnt[i])
		ch, m, err := l.compare(es, team)
		if err != nil {
			return l, fmt.Errorf("what %s knows: %w", me, err)
		}
		on, v := m.next()
		body := fmt.Sprintf("Text %d.", rng.Intn(4)) // equal texts happen
		to := members[rng.Intn(len(members))]
		op := func(o lifeOp) {
			o.by, o.saw = me, maps.Clone(l.knowsOp[i])
			l.knowsOp[i][len(l.ops)] = true
			l.ops = append(l.ops, o)
		}
		switch k := rng.Intn(20); {
		case hostile && k == 0:
			on := ""
			if len(es) > 0 {
				on = es[rng.Intn(len(es))].ID
			}
			sign(i, int64(rng.Intn(5)+1), on, to, body, rng.Intn(4) == 0, at)
		case hostile && k == 1 && m.latest != nil: // a copied key signs another
			sign(slices.Index(members, m.latest.by), m.latest.v, m.latest.on, to, body, rng.Intn(4) == 0, at)
		case k < 9: // release, hand over, or delete
			if on.owner != me || ch.Awaited {
				continue
			}
			if rng.Intn(3) > 0 {
				to = me
			}
			sign(i, v, on.id, to, body, rng.Intn(6) == 0, at)
			now, _, err := l.compare(l.known(l.knowsEnt[i]), team)
			if err != nil {
				return l, err
			}
			head, _ := now.Head()
			if head.Release.Version != v || now.Disputed || now.Pending != nil || len(now.Releases) != len(ch.Releases)+1 {
				return l, fmt.Errorf("%s's own version %d does not count (R2)", me, v)
			}
			if head.Release.Deleted {
				seen["deleted"]++
			}
		case k == 9: // reassign
			if !l.isOwner(l.knowsOp[i], me) || m.latest != nil && m.latest.deleted || m.latest == nil && !m.disputed {
				continue
			}
			op(lifeOp{anchor: Anchor{Owner: to, After: ch.Settled, Op: fmt.Sprintf("%x", sha256.Sum256(fmt.Append(nil, len(l.ops))))}})
			fmt.Fprintf(&l.log, "%s reassigns to %s after v%d\n", me, to, ch.Settled)
			now, _, err := l.compare(es, l.team(l.knowsOp[i]))
			if err != nil {
				return l, err
			}
			if now.Pending == nil || now.Pending.Owner != to || len(now.Releases) != len(ch.Releases) {
				return l, fmt.Errorf("%s's reassignment does not decide (R3)", me)
			}
			seen["reassigned"]++
		case k == 10 && i == 0: // the first member demotes another, unseen by them
			if to != me && l.isOwner(l.knowsOp[0], to) {
				op(lifeOp{demote: to})
				fmt.Fprintf(&l.log, "%s demotes %s\n", me, to)
				seen["demoted"]++
			}
		case k == 11 && m.latest != nil && !m.latest.deleted: // approve
			if hostile || m.latest.owner == me {
				e, err := bp.NewApproval(planDoc(t, me, body), me, at, m.latest.v, m.latest.text, "", sgn(me))
				if err != nil {
					t.Fatal(err)
				}
				know(i, e)
				seen["approved"]++
			}
		case k > 11: // take what another knows, the log first
			j := rng.Intn(len(members))
			before := ch
			maps.Copy(l.knowsOp[i], l.knowsOp[j])
			maps.Copy(l.knowsEnt[i], l.knowsEnt[j])
			fmt.Fprintf(&l.log, "%s takes from %s\n", me, members[j])
			now := Releases(l.known(l.knowsEnt[i]), tkid, l.team(l.knowsOp[i]))
			for id := range before.Void {
				if slices.ContainsFunc(now.Releases, func(r Link) bool { return r.Entry.ID == id }) {
					seen["counted again"]++
				}
			}
		}
	}
	return l, nil
}

// The program computes the chain, who is next, and the approval as the
// model does, for every member at every step; what a member does by the
// rules counts at once (R2, R3); and once all is known, members who keep
// the rules are never left disputed or without a next owner, but by a
// deletion (R7). KALKA_HISTORIES sets how many histories are tried.
func TestChainModel(t *testing.T) {
	n := 150
	if s := os.Getenv("KALKA_HISTORIES"); s != "" {
		n, _ = strconv.Atoi(s)
	}
	for _, hostile := range []bool{false, true} {
		t.Run(fmt.Sprintf("hostile=%v", hostile), func(t *testing.T) {
			t.Parallel()
			seen := map[string]int{}
			for seed := range int64(n) {
				l, err := newLife(t, seed, 40, hostile, seen)
				if err != nil {
					t.Fatalf("seed %d: %v\n%s", seed, err, l.log.String())
				}
				ops, es := map[int]bool{}, map[int]bool{}
				for i := range members {
					maps.Copy(ops, l.knowsOp[i])
					maps.Copy(es, l.knowsEnt[i])
				}
				team := l.team(ops)
				ch, m, err := l.compare(l.known(es), team)
				if err != nil {
					t.Fatalf("seed %d, all known: %v\n%s", seed, err, l.log.String())
				}
				head, _ := ch.Head()
				gone := head.Release.Deleted
				if !hostile && (ch.Disputed || ch.NextSigner() == "" && !gone) {
					t.Fatalf("seed %d: disputed %v, nobody is next\n%s", seed, ch.Disputed, l.log.String())
				}
				if ch.Disputed {
					seen["disputed at the end"]++
				}
				if gone && m.settled > head.Release.Version {
					t.Fatalf("seed %d: a deletion overrules a later reassignment\n%s", seed, l.log.String())
				}
				for _, why := range ch.Void {
					if strings.Contains(why, "overrules this deletion") {
						seen["deletion overruled"]++
					}
				}
			}
			t.Logf("%d histories: %v", n, seen)
			want := []string{"moved", "deleted", "reassigned", "demoted", "approved"}
			if n >= 1500 {
				want = append(want, "counted again", "deletion overruled") // rare
			}
			for _, k := range want {
				if seen[k] == 0 {
					t.Errorf("no history has: %s", k)
				}
			}
		})
	}
}
