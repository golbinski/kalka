package blueprint

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

const planA, planB = "4be1c0ffee0100000000000000000000", "4be1c0ffee0200000000000000000000"

// logOf is a domain whose log grows entry by entry, with its released texts.
type logOf struct {
	t    *testing.T
	d    *Document
	at   time.Time
	v    int64
	kept map[int64]*Document
	open []string // decisions no release took up
}

func newLog(t *testing.T) *logOf {
	d, _ := Parse([]byte(loansNode))
	l := &logOf{t: t, d: d, at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), v: 3, kept: map[int64]*Document{}}
	l.release()
	return l
}

func (l *logOf) add(e *Entry, err error) string {
	l.t.Helper()
	if err == nil {
		err = l.d.AddEntry(e)
	}
	if err != nil {
		l.t.Fatal(err)
	}
	return e.ID
}

func (l *logOf) tick() time.Time { l.at = l.at.Add(time.Minute); return l.at }

func (l *logOf) release() {
	l.v++
	l.add(NewRelease(l.d, "dana@example.org", l.tick(), l.v, "", false, l.open, "", signerOf(testKey("dana"))))
	l.open = nil
	l.kept[l.v], _ = Parse(l.d.Bytes())
}

// edit changes the body, as the owner does.
func (l *logOf) edit(from, to string) {
	l.t.Helper()
	s := string(l.d.Bytes())
	if !strings.Contains(s, from) {
		l.t.Fatalf("no %q", from)
	}
	l.d, _ = Parse([]byte(strings.Replace(s, from, to, 1)))
}

// adopt has olga propose an item of a plan and dana adopt it as as.
func (l *logOf) adopt(plan string, v int64, it ProposalItem, as string) {
	l.t.Helper()
	it.Hash = ItemHash(it.Text)
	p := Proposal{Target: "library.loans", SourceTeam: "lending", SourceID: plan, SourceVersion: v, SourcePlan: strings.Repeat("a", 64), Items: []ProposalItem{it}}
	id := l.add(NewProposal(l.d, "olga@example.org", l.tick(), p, signerOf(testKey("olga"))))
	l.open = append(l.open, l.add(NewDecision(l.d, "dana@example.org", l.tick(), Decision{Re: id, On: l.v, Items: []DecisionItem{{Name: it.Name, Adopted: true, As: as}}}, signerOf(testKey("dana")))))
}

func (l *logOf) mark(who, plan string, v, on int64, withdrawn bool) string {
	l.t.Helper()
	return l.add(NewImplemented(l.d, who, l.tick(), Implemented{Plan: PlanRef{"lending", plan, v}, Withdrawn: withdrawn, On: on}, signerOf(testKey("olga"))))
}

func (l *logOf) link(who string, k Link) string {
	l.t.Helper()
	return l.add(NewLink(l.d, who, l.tick(), k, signerOf(testKey("dana"))))
}

// state is the item in words.
func (l *logOf) state(name string, at int64) string {
	d := l.d
	if at > 0 {
		d = l.kept[at]
	}
	_, _, _, here := d.Item(name)
	p := l.d.FileItems().Pending(name, at, here, func(v int64) *Document { return l.kept[v] })
	if p == nil {
		return ""
	}
	s := fmt.Sprintf("%s by %s v%d", p.Case, map[string]string{planA: "A", planB: "B"}[p.Plan.ID], p.Plan.Version)
	if p.Until != "" {
		s += "; until " + p.Until
	}
	return s
}

func (l *logOf) want(name string, at int64, want string) {
	l.t.Helper()
	if got := l.state(name, at); got != want {
		l.t.Errorf("%s at v%d: %q, want %q", name, at, got, want)
	}
}

const (
	twice  = "invariant L3: A loan is renewed at most twice"
	thrice = "invariant L3: A loan is renewed at most three times"
	four   = "invariant L3: A loan is renewed at most four times"
	n1     = "invariant N1: Online and desk renewals give the same due date"
	l8     = "invariant L8: Online and desk renewals give the same due date"
)

// A new, a changed and a retired item: before and after the mark, and after it
// is taken away.
//
// kalka: kalka.documents#pending-from-the-log
func TestPendingItems(t *testing.T) {
	l := newLog(t)
	l.want("L3", 0, "")
	l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "N1", Case: CaseNew, Text: n1}, "L8")
	l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "L3", Case: CaseChange, Base: 4, Text: thrice}, "L3")
	l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "L5", Case: CaseRetire, Text: "retires L5"}, "L5")
	l.edit(twice, thrice+"\n"+l8)
	l.edit("invariant L5: A renewal needs the desk\n", "")
	pending := func(at int64) {
		t.Helper()
		l.want("L8", at, "new by A v3")
		l.want("L3", at, "change by A v3; until "+twice)
		l.want("L5", at, "retire by A v3; until invariant L5: A renewal needs the desk")
	}
	pending(0)
	l.want("L3", 4, "") // the version before says what holds
	l.release()
	pending(0)
	pending(5)
	l.mark("olga@example.org", planA, 4, 0, false)
	for _, n := range []string{"L8", "L3", "L5"} {
		l.want(n, 0, "")
	}
	if b := l.d.FileItems().From("L3", 0); len(b) != 1 || b[0].Implemented == "" || b[0].Plan.Version != 3 {
		t.Errorf("from %+v", b)
	}
	l.mark("olga@example.org", planA, 5, 0, true)
	pending(0)
	// Renamed by hand, the connection is lost until the owner links it.
	l.edit("L8:", "L9:")
	l.want("L9", 0, "")
	l.link("dana@example.org", Link{Item: "L9", Case: CaseNew, On: 5, Plan: PlanRef{"lending", planA, 3}, Owner: "olga@example.org"})
	l.want("L9", 0, "new by A v3")
}

// Two plans change one rule: the later adoption counts, and what holds until
// then is the text of the first once that is built.
func TestPendingOfTwoPlans(t *testing.T) {
	for _, released := range []bool{true, false} {
		l := newLog(t)
		l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "L3", Case: CaseChange, Base: 4, Text: thrice}, "L3")
		l.edit(twice, thrice)
		if released {
			l.release()
		}
		l.adopt(planB, 2, ProposalItem{Kind: ItemInvariant, Name: "L3", Case: CaseChange, Base: 4, Text: four}, "L3")
		l.edit(thrice, four)
		l.release()
		l.want("L3", 0, "change by B v2; until "+twice)
		l.mark("olga@example.org", planA, 4, 0, false)
		l.want("L3", 0, "change by B v2; until "+thrice)
		l.mark("olga@example.org", planB, 3, 0, false)
		l.want("L3", 0, "")
	}
}

// Items changed by hand belong to no plan until the owner says so.
//
// kalka: kalka.documents#links-by-owner
func TestLinkedItems(t *testing.T) {
	l := newLog(t)
	l.edit(twice, thrice)
	l.edit("invariant L5: A renewal needs the desk\n", l8+"\n")
	l.want("L3", 0, "")
	a := PlanRef{"lending", planA, 3}
	stranger := l.link("olga@example.org", Link{Item: "L3", Case: CaseChange, Base: 4, On: 4, Plan: a, Owner: "olga@example.org"})
	l.want("L3", 0, "")
	if why := l.d.FileItems().Ignored[stranger]; !strings.Contains(why, "only dana@example.org") {
		t.Errorf("ignored: %q", why)
	}
	for _, k := range []Link{{Item: "L3", Case: CaseChange, Base: 4}, {Item: "L8", Case: CaseNew}, {Item: "L5", Case: CaseRetire, Base: 4}} {
		k.On, k.Plan, k.Owner = 4, a, "olga@example.org"
		l.link("dana@example.org", k)
	}
	l.release()
	for _, at := range []int64{0, 5} {
		l.want("L3", at, "change by A v3; until "+twice)
		l.want("L8", at, "new by A v3")
		l.want("L5", at, "retire by A v3; until invariant L5: A renewal needs the desk")
	}
	l.link("dana@example.org", Link{Item: "L3", On: 5, Unlinked: true})
	l.want("L3", 0, "")
	if b := l.d.FileItems().From("L3", 0); len(b) != 0 {
		t.Errorf("unlinked, from %+v", b)
	}
	// The plan's owner is known from the link.
	l.mark("olga@example.org", planA, 4, 0, false)
	l.want("L8", 0, "")
	l.want("L5", 0, "")
}

// Who may say that a plan is implemented, and which word counts.
func TestImplementedCounts(t *testing.T) {
	l := newLog(t)
	l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "N1", Case: CaseNew, Text: n1}, "L8")
	l.edit(twice, twice+"\n"+l8)
	for who, on := range map[string]int64{"jan@example.org": 0, "olga@example.org": 4} {
		id := l.mark(who, planA, 9, on, false)
		if l.d.FileItems().Ignored[id] == "" {
			t.Errorf("%s on v%d counts", who, on)
		}
	}
	l.want("L8", 0, "new by A v3")
	// The domain's owner, with the version proposed; the plan's owner after.
	l.mark("dana@example.org", planA, 3, 4, false)
	l.want("L8", 0, "")
	l.mark("olga@example.org", planA, 5, 0, true)
	l.want("L8", 0, "new by A v3")
	l.mark("dana@example.org", planA, 3, 4, false)
	l.want("L8", 0, "new by A v3")
	l.mark("olga@example.org", planA, 6, 0, false)
	l.want("L8", 0, "")
	// What a later version of the plan brought is not built with the earlier.
	l.adopt(planA, 8, ProposalItem{Kind: ItemInvariant, Name: "L3", Case: CaseChange, Base: 4, Text: thrice}, "L3")
	l.edit(twice, thrice)
	l.want("L3", 0, "change by A v8; until "+twice)
	l.want("L8", 0, "")

	// Any order of arrival gives the same.
	rel, rest := l.d.fileEntries()
	say := func(x ItemLog) string { return fmt.Sprintf("%+v %+v %+v", x.items, x.marks, x.Ignored) }
	want := say(ItemsOf(l.d.KalkaID(), rel, rest))
	for range 50 {
		rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		if got := say(ItemsOf(l.d.KalkaID(), rel, rest)); got != want {
			t.Fatalf("another order:\n%s\n%s", got, want)
		}
	}
}

func TestPendingBodies(t *testing.T) {
	for _, body := range []string{
		"linked · L9 · new · on:v4 · source:lending/" + planA + "@v3 · owner:olga@example.org",
		"linked · queue head · change · base:v2 · on:v4 · source:lending/" + planA + "@v3 · owner:olga@example.org",
		"unlinked · L5 · on:v4",
	} {
		if k, ok := (&Entry{Kind: KindLinked, Body: body}).Link(); !ok || k.Body() != body {
			t.Errorf("%s: %+v %v", body, k, ok)
		}
	}
	for _, body := range []string{"implemented · source:lending/" + planA + "@v4", "withdrawn · source:lending/" + planA + "@v5", "implemented · source:lending/" + planA + "@v3 · on:v7"} {
		if k, ok := (&Entry{Kind: KindImplemented, Body: body}).Implemented(); !ok || k.Body() != body {
			t.Errorf("%s: %+v %v", body, k, ok)
		}
	}
	for _, body := range []string{"linked · L9 · change · on:v4 · source:lending/" + planA + "@v3 · owner:olga@example.org", "linked · L9", ""} {
		if _, ok := (&Entry{Kind: KindLinked, Body: body}).Link(); ok {
			t.Errorf("read: %s", body)
		}
	}
	d, _ := Parse([]byte(loansNode))
	for _, kind := range []string{KindLinked, KindImplemented} {
		if _, err := Append(d, kind, "dana@example.org", time.Now(), "", "", "", "x", signerOf(testKey("dana"))); err == nil {
			t.Errorf("%s by hand", kind)
		}
	}
}

// What a copy or a move brings from another team is history there: nothing of
// it is pending, as nothing of it is approved or proposed.
func TestPendingAfterTransfer(t *testing.T) {
	l := newLog(t)
	l.adopt(planA, 3, ProposalItem{Kind: ItemInvariant, Name: "N1", Case: CaseNew, Text: n1}, "L8")
	l.edit(twice, thrice+"\n"+l8)
	l.link("dana@example.org", Link{Item: "L3", Case: CaseChange, Base: 4, On: 4, Plan: PlanRef{"lending", planB, 1}, Owner: "olga@example.org"})
	l.mark("olga@example.org", planA, 3, 0, false)
	l.want("L8", 0, "")
	l.want("L3", 0, "change by B v1; until "+twice)
	var ids []string
	for _, it := range l.d.Items() {
		ids = append(ids, it.Entry.ID)
	}
	const other = "5ce1c0ffee0100000000000000000000"
	cp := mustParse(t, strings.Replace(string(l.d.Bytes()), l.d.KalkaID(), other, 1))
	tr := Transfer{Mode: "copy", FromTeam: "lending", FromID: l.d.KalkaID(), Source: strings.Repeat("1", 64),
		ToTeam: "lockers", To: strings.Repeat("2", 64), Plan: cp.PlanHash(), History: strings.Repeat("3", 64), Entries: ids, Version: 1}
	e, err := NewEntry(KindTransfer, "dana@example.org", l.tick(), "", cp.Rev(), tr.body())
	if err == nil {
		err = cp.AddEntry(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	if x := cp.FileItems(); len(x.Names()) != 0 || len(x.marks) != 0 || len(x.Ignored) != 0 {
		t.Errorf("a copy has %+v", x)
	}
	l.add(e, nil) // in the source of a move they still count
	l.want("L3", 0, "change by B v1; until "+twice)
}
