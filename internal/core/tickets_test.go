package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/plugin"
	"github.com/golbinski/kalka/internal/resolve"
)

// ticketed is a team of two with an approved plan of the courier's that names
// DEV-123, and one tracker for both.
type ticketed struct {
	t              *testing.T
	depot, courier *node
	id             string
	jira           *fakeTracker
}

func newTicketed(t *testing.T) *ticketed {
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	x := &ticketed{t: t, depot: ns[0], courier: ns[1], jira: newTracker(false)}
	x.jira.caps.Issue.Fields = append(x.jira.caps.Issue.Fields, "outcome")
	x.jira.closed = map[string]string{}
	x.depot.usePlugins(x.jira)
	x.courier.usePlugins(x.jira)
	x.courier.write("redelivery.md", issueDoc)
	waitIndexed(t, x.courier, 1)
	x.id = x.courier.share("redelivery.md", x.depot)
	if _, err := x.courier.d.Approve(x.path(), "", nil); err != nil {
		t.Fatal(err)
	}
	x.courier.replicate(x.depot)
	return x
}

func (x *ticketed) path() string { return must(x.courier.teamFile(x.id)) }

// closed closes the ticket with an outcome; "-" opens it again.
func (x *ticketed) closed(outcome string) {
	x.jira.mu.Lock()
	defer x.jira.mu.Unlock()
	delete(x.jira.closed, "DEV-123")
	if outcome != "-" {
		x.jira.closed["DEV-123"] = outcome
	}
}

// look has n ask the tracker anew and read the answer, and returns the
// notices this raised.
func (x *ticketed) look(n *node) []Notice {
	x.t.Helper()
	events, stop := n.d.bus.Subscribe()
	defer stop()
	n.d.issues.ForgetScheme("jira")
	n.d.askTickets(x.t.Context())
	ref, _ := bp.ParseIssue("jira:DEV-123")
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if m, _, _ := n.d.issues.Known(ref); m != nil {
			break
		}
		if n != x.courier {
			break // nothing is asked for them
		}
	}
	n.d.readTickets()
	var out []Notice
	for {
		select {
		case e := <-events:
			if nt, ok := e.Data.(Notice); ok && (nt.Kind == NoticeTicket || nt.Kind == NoticeMarked) {
				out = append(out, nt)
			}
		default:
			return out
		}
	}
}

func (x *ticketed) asks(n *node) *WaitingItem {
	x.t.Helper()
	items, err := n.d.Waiting("")
	if err != nil {
		x.t.Fatal(err)
	}
	for i := range items {
		if items[i].Kind == WaitTicket {
			return &items[i]
		}
	}
	return nil
}

func (x *ticketed) marked() bool { return marked(x.courier.teamDoc(x.id)) }

func (x *ticketed) want(ask, blocked string) {
	x.t.Helper()
	it := x.asks(x.courier)
	switch {
	case ask == "" && it != nil:
		x.t.Fatalf("asked: %+v", *it)
	case ask != "" && (it == nil || it.Ask != ask || !strings.Contains(it.Blocked, blocked) || blocked == "" && it.Blocked != ""):
		x.t.Fatalf("want %s (%s), got %+v", ask, blocked, it)
	}
}

func (x *ticketed) must(err error) {
	x.t.Helper()
	if err != nil {
		x.t.Fatal(err)
	}
}

// Each kind of closed ticket asks its question, once, and only its owner.
//
// kalka: kalka.documents#order-is-the-owners
func TestTicketAsks(t *testing.T) {
	x := newTicketed(t)
	if n := x.look(x.courier); len(n) != 0 {
		t.Fatalf("an open ticket: %+v", n)
	}
	x.want("", "")
	for _, c := range []struct{ outcome, ask, says string }{
		{plugin.OutcomeDone, AskMark, "DEV-123 is done. Mark"},
		{"", AskMark, "DEV-123 is closed. Mark"},
		{plugin.OutcomeDropped, AskArchive, "closed without being done. Archive"},
	} {
		x.closed(c.outcome)
		n := x.look(x.courier)
		if len(n) != 1 || !strings.Contains(n[0].Message, c.says) {
			t.Fatalf("%q: %+v", c.outcome, n)
		}
		x.want(c.ask, "")
		if n := x.look(x.courier); len(n) != 0 {
			t.Fatalf("%q told twice: %+v", c.outcome, n)
		}
		if n := x.look(x.depot); len(n) != 0 || x.asks(x.depot) != nil {
			t.Fatalf("%q asked another member: %+v", c.outcome, n)
		}
	}

	// Put off, it stays away until the ticket changes, over a restart too.
	x.must(x.courier.d.TicketLater(x.path()))
	x.want("", "")
	x.courier.d.tix = newTickets(x.courier.cfgDir)
	if n := x.look(x.courier); len(n) != 0 {
		t.Fatalf("put off: %+v", n)
	}
	x.want("", "")
	x.closed("-")
	x.look(x.courier)
	x.closed(plugin.OutcomeDropped)
	if n := x.look(x.courier); len(n) != 1 {
		t.Fatalf("closed again: %+v", n)
	}
	x.want(AskArchive, "")

	// A tracker that cannot be reached is no answer: what it said stands.
	x.jira.mu.Lock()
	x.jira.offline = true
	x.jira.mu.Unlock()
	x.courier.d.readTickets()
	x.want(AskArchive, "")
	x.must(x.courier.d.Archive(x.path(), true))
	x.want("", "")
}

// A plan that is not as approved cannot be marked yet; the question says why,
// and a standing order asks as well.
func TestTicketAsksBeforeAnUnapprovedText(t *testing.T) {
	x := newTicketed(t)
	x.must(x.courier.d.OrderMark(x.path(), true))
	x.courier.follow("redelivery.md", x.path())
	x.courier.edit("redelivery.md", "the next day", "the same evening")
	x.closed(plugin.OutcomeDone)
	if n := x.look(x.courier); len(n) != 1 || n[0].Kind != NoticeTicket {
		t.Fatalf("edits: %+v", n)
	}
	x.want(AskMark, "not released")
	if _, err := x.courier.d.Release(x.path(), "", nil); err != nil {
		t.Fatal(err)
	}
	x.look(x.courier)
	x.want(AskMark, "changed since it was approved")
	if x.marked() {
		t.Fatal("marked a text nobody approved")
	}
	if _, err := x.courier.d.Approve(x.path(), "", nil); err != nil {
		t.Fatal(err)
	}
	if n := x.look(x.courier); len(n) != 1 || n[0].Kind != NoticeMarked || !x.marked() {
		t.Fatalf("approved: %+v", n)
	}
}

// With a standing order a ticket that is done marks the plan, and nothing
// else does. Undo ends the order for this plan.
//
// kalka: kalka.documents#order-is-the-owners, kalka.documents#order-is-local
func TestTicketMarksByOrder(t *testing.T) {
	for _, all := range []bool{false, true} {
		x := newTicketed(t)
		if all {
			x.courier.d.SetMarkWhenDone(true)
			x.depot.d.SetMarkWhenDone(true)
		} else {
			x.must(x.courier.d.OrderMark(x.path(), true))
			if err := x.depot.d.OrderMark(must(x.depot.teamFile(x.id)), true); KindOf(err) != KindNotOwner {
				t.Fatalf("a member ordered it: %v", err)
			}
		}
		for _, o := range []string{"", plugin.OutcomeDropped} {
			x.closed(o)
			if n := x.look(x.courier); len(n) != 1 || n[0].Kind != NoticeTicket || x.marked() {
				t.Fatalf("%q: %+v", o, n)
			}
		}
		x.closed(plugin.OutcomeDone)
		if n := x.look(x.depot); len(n) != 0 || x.marked() {
			t.Fatalf("another member's kalka: %+v", n)
		}
		n := x.look(x.courier)
		if len(n) != 1 || n[0].Kind != NoticeMarked || !x.marked() || n[0].Path != x.path() || !strings.Contains(n[0].Path, "implemented") {
			t.Fatalf("done: %+v", n)
		}
		x.want("", "")

		// Opened again it asks, and does nothing itself.
		x.closed("-")
		if n := x.look(x.courier); len(n) != 1 || !strings.Contains(n[0].Message, "opened again") || !x.marked() {
			t.Fatalf("opened again: %+v", n)
		}
		x.want(AskUnmark, "")
		x.must(x.courier.d.TicketLater(x.path()))
		x.want("", "")
		x.closed(plugin.OutcomeDone)
		x.look(x.courier)
		x.closed("-")
		x.look(x.courier)
		x.want(AskUnmark, "")

		// Taken away while the ticket is open: the order stands.
		if _, err := x.courier.d.Implement(x.path(), false); err != nil {
			t.Fatal(err)
		}
		x.want("", "")
		x.closed(plugin.OutcomeDone)
		if x.look(x.courier); !x.marked() {
			t.Fatal("done again: not marked")
		}

		// Undo while it is closed: never again by itself, and no question
		// before the ticket changes.
		if _, err := x.courier.d.Implement(x.path(), false); err != nil {
			t.Fatal(err)
		}
		if n := x.look(x.courier); len(n) != 0 || x.marked() {
			t.Fatalf("undone: %+v", n)
		}
		x.want("", "")
		x.closed("-")
		x.look(x.courier)
		x.closed(plugin.OutcomeDone)
		if n := x.look(x.courier); len(n) != 1 || n[0].Kind != NoticeTicket || x.marked() {
			t.Fatalf("the same ticket marked it again: %+v", n)
		}
		x.want(AskMark, "")
		x.must(x.courier.d.OrderMark(x.path(), true))
		if x.look(x.courier); !x.marked() {
			t.Fatal("ordered anew: not marked")
		}
	}
}

// A plan marked by hand before its ticket was closed is not asked about.
func TestTicketStillOpenAfterTheMark(t *testing.T) {
	x := newTicketed(t)
	if _, err := x.courier.d.Implement(x.path(), true); err != nil {
		t.Fatal(err)
	}
	if n := x.look(x.courier); len(n) != 0 {
		t.Fatalf("%+v", n)
	}
	x.want("", "")
}

// An order ends when the plan gets another owner, and does not come back with
// it. It is in no document.
//
// kalka: kalka.documents#order-is-local, kalka#plugins-stay-local
func TestTicketOrderEndsWithTheOwner(t *testing.T) {
	x := newTicketed(t)
	order := func(n *node) bool {
		v := issueOf(t, n, must(n.teamFile(x.id)))
		return v.Ticket != nil && v.Ticket.On
	}
	if order(x.courier) {
		t.Fatal("on at first")
	}
	before, _ := os.ReadFile(x.path())
	x.must(x.courier.d.OrderMark(x.path(), true))
	if !order(x.courier) {
		t.Fatal("not on")
	}
	if after, _ := os.ReadFile(x.path()); string(after) != string(before) {
		t.Fatalf("written into the document:\n%s", after)
	}
	if st, err := os.Stat(filepath.Join(x.courier.cfgDir, TicketsFile)); err != nil || os.PathSeparator == '/' && st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("%v %v", st, err)
	}
	if _, err := x.courier.d.Handoff(x.path(), x.depot.email); err != nil {
		t.Fatal(err)
	}
	x.courier.replicate(x.depot)
	if order(x.depot) {
		t.Fatal("the new owner starts with an order")
	}
	if _, err := x.depot.d.Handoff(must(x.depot.teamFile(x.id)), x.courier.email); err != nil {
		t.Fatal(err)
	}
	x.depot.replicate(x.courier)
	x.closed(plugin.OutcomeDone)
	if n := x.look(x.courier); len(n) != 1 || n[0].Kind != NoticeTicket || x.marked() || order(x.courier) {
		t.Fatalf("the order came back: %+v", n)
	}
}

// While kalka runs, an answer of the tracker is read as it comes, whoever
// asked, and a start catches up.
func TestTicketLoop(t *testing.T) {
	x := newTicketed(t)
	x.closed(plugin.OutcomeDone)
	x.must(x.courier.d.tix.change(x.id, func(r *ticketRec) { on := true; r.Order, r.Since = &on, 1 }))
	is := resolve.NewIssues(x.jira, x.courier.d.now, "", nil)
	x.courier.d.issues = is
	is.OnFetched(func() { x.courier.d.readTickets() })
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { defer close(ended); x.courier.d.ticketLoop(ctx) }()
	defer func() { stop(); <-ended }()
	// The record is written last.
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if rec, _ := x.courier.d.tix.get(x.id); rec.Closed && x.marked() {
			break
		}
		if time.Now().After(end) {
			t.Fatal("not marked")
		}
	}
	x.jira.mu.Lock()
	defer x.jira.mu.Unlock()
	if x.jira.metaCalls != 1 {
		t.Fatalf("asked %d times", x.jira.metaCalls)
	}
}
