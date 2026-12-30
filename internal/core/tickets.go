package core

// The tickets of the local user's plans (spec 6.8, 10.5). A tracker often
// knows that a plan is built: its ticket was closed. The owner's own kalka
// looks once an hour and asks the owner, or marks the plan by their standing
// order. What it knows is kept in the configuration folder, never in a
// document, and never told to a teammate.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/plugin"
)

// TicketsFile is the file in the configuration folder, never replicated.
const TicketsFile = "tickets.json"

// TicketEvery is how often the trackers are asked while kalka runs.
var TicketEvery = time.Hour

// What a ticket asks of the owner.
const (
	AskMark    = "mark"    // closed: mark the plan as implemented?
	AskArchive = "archive" // dropped: archive the plan?
	AskUnmark  = "unmark"  // opened again: take the mark away?
)

// ticketRec is what is known of one plan's ticket here.
type ticketRec struct {
	// Order is the standing order for this plan; nil follows the one for
	// all plans. Since is the plan's version when this record began: it ends
	// when another owner released a later one.
	Order *bool `json:"order,omitempty"`
	Since int64 `json:"since"`
	// Told is the state the owner was notified of, at At; Later the one a
	// question was put off for.
	Told  string `json:"told,omitempty"`
	At    string `json:"at,omitempty"`
	Later string `json:"later,omitempty"`
	// Closed: the ticket was seen closed while the plan was marked.
	Closed bool `json:"closed,omitempty"`
}

type tickets struct {
	file string
	run  sync.Mutex // one reading at a time
	mu   sync.Mutex
	all  bool
	recs map[string]ticketRec // by document id
}

func newTickets(configDir string) *tickets {
	t := &tickets{recs: map[string]ticketRec{}}
	if configDir != "" {
		t.file = filepath.Join(configDir, TicketsFile)
		if raw, err := os.ReadFile(t.file); err == nil {
			var saved map[string]ticketRec
			if json.Unmarshal(raw, &saved) == nil && saved != nil {
				t.recs = saved
			}
		}
	}
	return t
}

func (t *tickets) get(id string) (rec ticketRec, ordered bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec = t.recs[strings.ToLower(id)]
	if rec.Order != nil {
		return rec, *rec.Order
	}
	return rec, t.all
}

// change applies f to the record of a plan and saves what changed.
func (t *tickets) change(id string, f func(*ticketRec)) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	id = strings.ToLower(id)
	was := t.recs[id]
	rec := was
	f(&rec)
	if rec == was {
		return nil
	}
	if rec == (ticketRec{Since: rec.Since}) {
		delete(t.recs, id)
	} else {
		t.recs[id] = rec
	}
	if t.file == "" {
		return nil
	}
	raw, err := json.Marshal(t.recs)
	if err != nil {
		return err
	}
	return fsutil.WritePrivate(t.file, raw)
}

// ticketState is what a question is about: open, or closed with its outcome
// and status. "" when the tracker gave no answer.
func ticketState(m *plugin.IssueMeta) string {
	switch {
	case m == nil || !m.OK || m.Status == nil:
		return ""
	case m.Status.Category != plugin.CategoryDone:
		return "open"
	}
	return "closed/" + m.Outcome + "/" + m.Status.Name
}

// ticket is the ticket of a plan the local user owns, as last heard.
type ticket struct {
	id, path, title string
	ref             bp.IssueRef
	version         int64
	at              time.Time // when the tracker said so
	state, outcome  string
	fresh           bool
	marked          bool
	ask             string // "" for nothing
	blocked         string // why ask cannot be done now
}

// ticketOf reads what the ticket of the plan at path asks of the local user,
// or false when the plan is not theirs, or has no part in this.
func (d *Node) ticketOf(path string, doc *bp.Document) (ticket, bool) {
	t := ticket{id: doc.KalkaID(), path: path, title: doc.Title()}
	ref, ok := doc.Issue()
	if !ok || t.id == "" || doc.IsDomain() || doc.IsSeed() || doc.Deleted() || !d.ownsAt(path, doc) {
		return t, false
	}
	if _, archived := doc.Archived(); archived {
		return t, false
	}
	if _, shared := d.teamDirAt(path); !shared {
		return t, false
	}
	t.ref, t.marked, t.version = ref, marked(doc), d.versionOf(path, doc)
	approval := d.approvalAt(path, doc).State
	if !t.marked && approval != bp.ApprovalApproved && approval != bp.ApprovalChanged {
		return t, false
	}
	var m *plugin.IssueMeta
	m, t.at, t.fresh = d.issues.Known(ref)
	if t.state = ticketState(m); t.state == "" {
		return t, true
	}
	t.outcome = m.Outcome
	rec, _ := d.tix.get(t.id)
	switch {
	case t.marked && t.state == "open" && rec.Closed:
		t.ask = AskUnmark
	case t.marked || t.state == "open":
		return t, true
	case t.outcome == plugin.OutcomeDropped:
		t.ask = AskArchive
	default:
		t.ask = AskMark
	}
	ts := d.teamDocState(path, doc)
	switch {
	case ts == nil || !ts.Held || !ts.CanAct:
		t.ask = "" // no longer theirs to release
	case ts.Unrel:
		t.blocked = "it has edits that are not released"
	case t.ask == AskMark && approval == bp.ApprovalChanged:
		t.blocked = "it changed since it was approved"
	}
	return t, true
}

// orders reports whether the standing order marks the plan now.
func (t ticket) orders(ordered bool) bool {
	return ordered && t.ask == AskMark && t.outcome == plugin.OutcomeDone && t.blocked == ""
}

// question is the sentence for the owner.
func (t ticket) question() string {
	q := ""
	switch t.ask {
	case AskMark:
		q = t.ref.Payload + " is closed. Mark “" + t.title + "” as implemented?"
		if t.outcome == plugin.OutcomeDone {
			q = t.ref.Payload + " is done. Mark “" + t.title + "” as implemented?"
		}
	case AskArchive:
		q = t.ref.Payload + " was closed without being done. Archive “" + t.title + "”?"
	case AskUnmark:
		q = t.ref.Payload + " was opened again. Take the implemented mark of “" + t.title + "” away?"
	}
	if t.blocked != "" {
		q += " First, " + t.blocked + "."
	}
	return q
}

// ticketWaiting is the question a ticket puts into Needs you.
func (d *Node) ticketWaiting(path string, doc *bp.Document, base WaitingItem) (WaitingItem, bool) {
	t, ok := d.ticketOf(path, doc)
	if !ok || t.ask == "" {
		return WaitingItem{}, false
	}
	rec, ordered := d.tix.get(t.id)
	if rec.Later == t.state || t.orders(ordered) && rec.Told != t.state {
		return WaitingItem{}, false // put off, or about to be marked
	}
	base.Kind, base.Ask, base.Blocked, base.Message = WaitTicket, t.ask, t.blocked, t.question()
	base.At = t.at.UTC().Format(bp.TimeLayout)
	if rec.Told == t.state {
		base.At = rec.At
	}
	return base, true
}

// ticketLoop asks the trackers when kalka starts and then once an hour, by
// the clock on the wall: a computer that slept is late, and asks at once.
func (d *Node) ticketLoop(ctx context.Context) {
	tick := time.NewTicker(min(time.Minute, TicketEvery))
	defer tick.Stop()
	for {
		last := time.Now().Round(0)
		d.askTickets(ctx)
		d.readTickets()
		for since := time.Duration(0); since >= 0 && since < TicketEvery; since = time.Since(last) {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}
}

// askTickets has the trackers asked about the tickets of the local user's
// plans, one batch for each, through the cache. What they answer is read by
// readTickets.
func (d *Node) askTickets(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	var refs []bp.IssueRef
	d.eachTicket(func(t ticket) { refs = append(refs, t.ref) })
	if len(refs) > 0 {
		// The first look at a scheme only learns what its plugin can do.
		d.issues.Lookup(refs, func() {
			d.bus.Publish(BusEvent{Type: "issues"})
			d.askTickets(ctx)
		})
	}
}

// eachTicket calls f for the ticket of every plan of the local user, and
// forgets what was kept of the plans that became someone else's.
func (d *Node) eachTicket(f func(ticket)) {
	for _, in := range d.Store.List() {
		if in.Issue == "" || in.KalkaID == "" || in.Duplicate || in.Archived {
			continue
		}
		file, err := d.Store.Load(in.Path)
		if err != nil {
			continue
		}
		d.endOrder(file.Path, file.Doc)
		if t, ok := d.ticketOf(file.Path, file.Doc); ok {
			f(t)
		}
	}
}

// endOrder forgets what is kept of a plan that is someone else's, or was in
// between: a new owner decides anew.
func (d *Node) endOrder(path string, doc *bp.Document) {
	rec, _ := d.tix.get(doc.KalkaID())
	if rec == (ticketRec{}) {
		return
	}
	gone := !d.ownsAt(path, doc)
	if h, err := d.heldAt(path); err == nil && !gone {
		for _, l := range merge.Releases(entriesOf(doc), doc.KalkaID(), h.team()).Releases {
			gone = gone || l.Release.Version > rec.Since && !bp.SameEmail(l.Release.Owner, d.self.Email)
		}
	}
	if gone {
		d.saveTicket(doc.KalkaID(), func(r *ticketRec) { *r = ticketRec{} })
	}
}

func (d *Node) saveTicket(id string, f func(*ticketRec)) {
	if err := d.tix.change(id, f); err != nil {
		d.logf("%s: %v", TicketsFile, err)
	}
}

// readTickets acts on what the trackers last said: it marks the plans a
// standing order is for, and notifies the owner once of every other question.
func (d *Node) readTickets() {
	d.tix.run.Lock()
	defer d.tix.run.Unlock()
	changed := false
	d.eachTicket(func(t ticket) {
		if t.state == "" || d.isStopping() {
			return
		}
		rec, ordered := d.tix.get(t.id)
		if t.orders(ordered) && !t.fresh {
			return // an old answer marks nothing; the next one will
		}
		if t.orders(ordered) {
			_, err := d.Implement(t.path, true)
			if err == nil {
				d.saveTicket(t.id, func(r *ticketRec) { r.Told, r.At, r.Later, r.Closed, r.Since = "", "", "", true, t.version })
				d.tellMarked(t)
				changed = true
				return
			}
			d.logf("%s is done, but %s was not marked: %v", t.ref, t.path, err)
		}
		at := d.now().UTC().Format(bp.TimeLayout)
		d.saveTicket(t.id, func(r *ticketRec) {
			if r.Later != t.state {
				r.Later = ""
			}
			r.Closed = t.marked && (r.Closed || t.state != "open")
			if r.Since == 0 {
				r.Since = t.version
			}
			if t.ask == "" {
				r.Told, r.At = "", ""
			} else if r.Told != t.state {
				r.Told, r.At = t.state, at
			}
		})
		if t.ask != "" && rec.Told != t.state && rec.Later != t.state {
			dir, _ := d.teamDirAt(t.path)
			d.notice(Notice{Kind: NoticeTicket, Title: t.title, Team: dir.Name, Message: t.question()})
			changed = true
		}
	})
	if changed {
		d.bus.Publish(BusEvent{Type: "waiting"})
	}
}

func (d *Node) tellMarked(t ticket) {
	path := t.path
	if f, err := d.Store.Find(t.id); err == nil && f != nil {
		path = f.Path // the mark moved the file
	}
	dir, _ := d.teamDirAt(path)
	d.notice(Notice{Kind: NoticeMarked, Title: t.title, Path: path, Team: dir.Name,
		Message: t.ref.Payload + " is done, so “" + t.title + "” is marked as implemented"})
}

// markTaken is called when the mark of a plan was taken away, or ended with a
// release: the ticket as it is now neither marks the plan again nor asks.
// While the ticket is open, that is only what the ticket says too, and a
// standing order stays.
func (d *Node) markTaken(id string) {
	f, err := d.Store.Find(id)
	if id == "" || err != nil || f == nil {
		return
	}
	ref, ok := f.Doc.Issue()
	if !ok || !d.ownsAt(f.Path, f.Doc) {
		return
	}
	m, _, _ := d.issues.Known(ref)
	state := ticketState(m)
	_, ordered := d.tix.get(id)
	d.saveTicket(id, func(r *ticketRec) {
		r.Told, r.At, r.Closed = "", "", false
		if state == "open" || state == "" && !ordered {
			return
		}
		r.Order, r.Later, r.Since = ptrBool(false), state, d.versionOf(f.Path, f.Doc)
	})
}

func ptrBool(b bool) *bool { return &b }

func (d *Node) versionOf(path string, doc *bp.Document) int64 {
	h, err := d.heldAt(path)
	if err != nil {
		return 0
	}
	head, _ := merge.Releases(entriesOf(doc), doc.KalkaID(), h.team()).Head()
	return head.Release.Version
}

// TicketOrder is the standing order for one plan, for its owner.
type TicketOrder struct {
	// On: kalka marks the plan when its ticket is done; All: so it does for
	// every plan of the local user, unless one says otherwise.
	On  bool `json:"on"`
	All bool `json:"all,omitempty"`
}

// ticketOrder is the order shown with a document, or nil when there is
// nothing to order.
func (d *Node) ticketOrder(path string, doc *bp.Document, canAsk bool) *TicketOrder {
	if !canAsk || doc.KalkaID() == "" || doc.IsDomain() || doc.IsSeed() || marked(doc) {
		return nil
	}
	if _, archived := doc.Archived(); archived {
		return nil
	}
	if ts := d.teamDocState(path, doc); ts == nil || !ts.Held || !ts.CanAct {
		return nil
	}
	_, on := d.tix.get(doc.KalkaID())
	d.tix.mu.Lock()
	defer d.tix.mu.Unlock()
	return &TicketOrder{On: on, All: d.tix.all}
}

// ownTicket loads a document the local user owns that names an issue.
func (d *Node) ownTicket(path string) (string, *bp.Document, error) {
	f, err := d.Store.Load(d.resolve(path))
	if err != nil {
		return "", nil, err
	}
	if _, ok := f.Doc.Issue(); !ok {
		return "", nil, errors.New("this blueprint names no issue: add `kalka_issue: <scheme>:<key>` to its frontmatter")
	}
	if f.Doc.IsDomain() {
		return "", nil, errors.New("a domain document is not implemented; its plans are")
	}
	if ts := d.teamDocState(f.Path, f.Doc); ts == nil || !ts.Held {
		return "", nil, &Error{Kind: KindInPersonal, Msg: "only a team's blueprint is marked by its ticket: publish it to a team first"}
	} else if !ts.CanAct {
		return "", nil, &Error{Kind: KindNotOwner, Msg: "only the owner (" + f.Doc.Owner() + ") decides whether its ticket marks this blueprint"}
	}
	return f.Path, f.Doc, nil
}

// OrderMark gives or ends the standing order for one plan: mark it as
// implemented when its ticket is done.
func (d *Node) OrderMark(path string, on bool) error {
	path, doc, err := d.ownTicket(path)
	if err != nil {
		return err
	}
	since := d.versionOf(path, doc)
	if err := d.tix.change(doc.KalkaID(), func(r *ticketRec) { r.Order, r.Since = &on, since }); err != nil {
		return err
	}
	d.bus.Publish(BusEvent{Type: "waiting"})
	d.lookSoon()
	return nil
}

// SetMarkWhenDone sets the standing order for all plans of the local user.
func (d *Node) SetMarkWhenDone(on bool) {
	d.tix.mu.Lock()
	was := d.tix.all
	d.tix.all = on
	d.tix.mu.Unlock()
	if was != on {
		d.lookSoon()
	}
}

// lookSoon has the tickets asked about and read now, while the node runs.
func (d *Node) lookSoon() {
	if d.stopping == nil || d.isStopping() {
		return
	}
	d.background(func() { d.askTickets(d.stopping); d.readTickets() })
}

// TicketLater puts off what the ticket of a plan asks, until the ticket
// changes.
func (d *Node) TicketLater(path string) error {
	path, doc, err := d.ownTicket(path)
	if err != nil {
		return err
	}
	t, ok := d.ticketOf(path, doc)
	if !ok || t.ask == "" {
		return errors.New("its ticket asks nothing")
	}
	since := d.versionOf(path, doc)
	if err := d.tix.change(t.id, func(r *ticketRec) { r.Later, r.Since = t.state, since }); err != nil {
		return err
	}
	d.bus.Publish(BusEvent{Type: "waiting"})
	return nil
}
