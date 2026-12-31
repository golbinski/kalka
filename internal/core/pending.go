package core

// Pending implementation (spec 6.21): marking a plan as implemented tells
// each domain that has something of it, with an entry in the domain's log;
// the domain's owner links items changed by hand to a plan, and may say for
// a plan that it is implemented. The state is computed in blueprint.ItemsOf.

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/golbinski/kalka/internal/addr"
	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/merge"
)

// ownedDomain is the domain document at path, for its owner to write to its
// log, with the latest release.
func (d *Node) ownedDomain(path, does string) (*domainTarget, merge.Link, error) {
	f, err := d.Store.ReadAt(d.resolve(path))
	if err != nil {
		return nil, merge.Link{}, err
	}
	if !f.Doc.IsDomain() {
		return nil, merge.Link{}, fmt.Errorf("%s is not a domain document", d.rel(f.Path))
	}
	t, err := d.domainTargetOf(f.Doc.Team(), f.Doc.DomainName())
	if err != nil {
		return nil, merge.Link{}, err
	}
	head, err := d.ownsDomain(t, does)
	return t, head, err
}

// ownsDomain is the latest release of the domain, when it names the local
// user as its owner.
func (d *Node) ownsDomain(t *domainTarget, does string) (merge.Link, error) {
	ch := merge.Releases(entriesOf(t.doc), t.doc.KalkaID(), t.h.team())
	head, ok := ch.Head()
	if !ok {
		return head, errors.New("the domain document has no release yet")
	}
	if releaser, _ := nextReleaser(ch, t.doc.Owner()); !bp.SameEmail(releaser, d.self.Email) || !bp.SameEmail(head.Release.Owner, d.self.Email) {
		return head, &Error{Kind: KindNotOwner, Msg: fmt.Sprintf("only %s, the domain's owner, %s", head.Release.Owner, does)}
	}
	return head, nil
}

// planMark is the released plan at path, for its owner: its latest version and
// whether that is marked; ok is false when the local user is not its owner.
func (d *Node) planMark(path string, doc *bp.Document) (p bp.PlanRef, marked, ok bool) {
	h, err := d.heldAt(path)
	if err != nil || doc.IsDomain() || doc.KalkaID() == "" || h.dir.Name != doc.Team() {
		return p, false, false
	}
	head, held := merge.Releases(entriesOf(doc), doc.KalkaID(), h.team()).Head()
	if !held || !bp.SameEmail(head.Release.Owner, d.self.Email) {
		return p, false, false
	}
	_, marked = d.released(path, doc).Implemented()
	return bp.PlanRef{Team: h.dir.Name, ID: strings.ToLower(doc.KalkaID()), Version: head.Release.Version}, marked, true
}

// tellDomains tells every domain that has something of the plan at path
// whether it is implemented. It writes only what is missing, so it can be
// asked again; after is set right after the mark was taken away, when it also
// takes back what a domain's owner said for the plan. With look it writes
// nothing and lists what it would write.
func (d *Node) tellDomains(path string, after, look bool) []ProposeLine {
	f, err := d.Store.ReadAt(d.resolve(path))
	if err != nil {
		return nil
	}
	plan, marked, ok := d.planMark(f.Path, f.Doc)
	if !ok {
		return nil
	}
	var out []ProposeLine
	for _, in := range d.Store.List() {
		if in.Domain == "" || in.Duplicate || in.Team == "" || in.ParseError != "" {
			continue
		}
		dom, err := d.Store.Read(in.Path)
		if err != nil || !dom.Doc.IsDomain() || dom.Doc.KalkaID() == "" {
			continue
		}
		l := dom.Doc.FileItems()
		if !l.Knows(plan) {
			continue
		}
		line := ProposeLine{Node: in.Domain, Domain: in.Team + "/" + in.Domain, Mark: true}
		m, said := l.Mark(plan)
		implemented := said && !m.Withdrawn
		if implemented == marked || implemented && m.On > 0 && !after {
			continue
		}
		t, err := d.domainTargetOf(in.Team, in.Domain)
		var on int64
		if err == nil && !l.MayMark(plan, d.self.Email) {
			// Handed over since: the domain knows another owner, but
			// believes its own.
			if _, head, err := d.ownedDomain(in.Path, "says this"); err == nil {
				on = head.Release.Version
			}
		}
		switch {
		case err != nil:
			line.Skipped = err.Error()
		case on == 0 && !l.MayMark(plan, d.self.Email):
			line.Skipped = fmt.Sprintf("it knows %s as the plan's owner; the domain's owner can say it", strings.Join(l.Owners(plan), ", "))
		case !look:
			e, err := d.addDomainEntry(t, nil, func(doc *bp.Document) (*bp.Entry, error) {
				return bp.NewImplemented(doc, addr.Canonical(d.self.Email), d.now(), bp.Implemented{Plan: plan, Withdrawn: !marked, On: on}, d.signerIn(t.h))
			})
			if err != nil {
				line.Skipped = err.Error()
			} else {
				line.Proposal = e.ID
			}
		}
		out = append(out, line)
	}
	return out
}

// TellDomains tells the domains that have something of the plan at path
// whether it is implemented, after the mark was set or taken away, and lists
// those it could not tell with the reason.
func (d *Node) TellDomains(path string, implemented bool) []ProposeLine {
	out := d.tellDomains(path, !implemented, false)
	if !implemented {
		return out
	}
	f, err := d.Store.Load(d.resolve(path))
	if err != nil {
		return out
	}
	for _, l := range d.unproposed(f.Path, f.Doc) {
		if l.Skipped != "" && !l.Mark {
			out = append(out, l)
		}
	}
	return out
}

// ImplementedFor is the domain owner's word that a plan is implemented, for
// one whose owner cannot say it here, or takes it back. plan is
// <team>/<kalka_id>, a kalka_id, or a file.
func (d *Node) ImplementedFor(path, plan string, implemented bool) error {
	t, head, err := d.ownedDomain(path, "says this for a plan")
	if err != nil {
		return err
	}
	l := t.doc.FileItems()
	p, err := d.planIn(l, t.doc, plan)
	if err != nil {
		return err
	}
	m, said := l.Mark(p)
	done := said && !m.Withdrawn && m.Plan.Version >= p.Version
	if done == implemented {
		return fmt.Errorf("nothing changes: %s says so already", t.doc.DomainName())
	}
	if said && m.Plan.Version > p.Version {
		return fmt.Errorf("%s, the plan's owner, said otherwise with version %d of the plan; that counts", m.By, m.Plan.Version)
	}
	_, err = d.addDomainEntry(t, nil, func(doc *bp.Document) (*bp.Entry, error) {
		return bp.NewImplemented(doc, addr.Canonical(d.self.Email), d.now(), bp.Implemented{Plan: p, Withdrawn: !implemented, On: head.Release.Version}, d.signerIn(t.h))
	})
	return err
}

// planIn finds a plan that brought something to dom, at the latest version
// that did.
func (d *Node) planIn(l bp.ItemLog, dom *bp.Document, plan string) (bp.PlanRef, error) {
	id := plan
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	if f, err := d.Store.Load(d.resolve(plan)); err == nil && f.Doc.KalkaID() != "" {
		id = f.Doc.KalkaID()
	}
	var found *bp.PlanRef
	for _, name := range l.Names() {
		for _, b := range l.From(name, 0) {
			if strings.EqualFold(b.Plan.ID, id) {
				p := b.Plan
				p.Version = l.Latest(p)
				found = &p
			}
		}
	}
	if found == nil {
		return bp.PlanRef{}, fmt.Errorf("%s has nothing of the plan %s", dom.DomainName(), plan)
	}
	return *found, nil
}

// releasedBy is the owner that version v of doc names.
func (d *Node) releasedBy(h *held, doc *bp.Document, v int64) string {
	for _, l := range merge.Releases(entriesOf(doc), doc.KalkaID(), h.team()).Releases {
		if l.Release.Version == v {
			return addr.Canonical(l.Release.Owner)
		}
	}
	return ""
}

// isMarked reports whether the plan held here is implemented, as released.
func (d *Node) isMarked(team, id string) bool {
	f, err := d.Store.Find(id)
	return err == nil && f != nil && f.Doc.Team() == team && marked(d.released(f.Path, f.Doc))
}

// sayIfMarked tells the domain, as its owner, that a plan held here is
// implemented already: something of it was adopted or linked just now.
func (d *Node) sayIfMarked(t *domainTarget, plan bp.PlanRef, on int64) error {
	if !d.isMarked(plan.Team, plan.ID) {
		return nil
	}
	_, err := d.addDomainEntry(t, nil, func(doc *bp.Document) (*bp.Entry, error) {
		return d.saysMarked(doc, t.h, plan, on)
	})
	if errors.Is(err, errSaid) {
		return nil
	}
	return err
}

// saysMarked is the entry for sayIfMarked, or errSaid.
func (d *Node) saysMarked(doc *bp.Document, h *held, plan bp.PlanRef, on int64) (*bp.Entry, error) {
	if m, ok := doc.FileItems().Mark(plan); ok && !m.Withdrawn && m.Plan.Version >= plan.Version {
		return nil, errSaid
	}
	return bp.NewImplemented(doc, addr.Canonical(d.self.Email), d.now(), bp.Implemented{Plan: plan, On: on}, d.signerIn(h))
}

var errSaid = errors.New("said already")

// versionsOf reads the released versions of a domain document, newest first,
// as far as they are kept.
func (d *Node) versionsOf(t *domainTarget) func(v int64) *bp.Document {
	ds := d.reading().domains()
	return func(v int64) *bp.Document { return ds.Version(t.h.dir.Name, t.doc.DomainName(), v) }
}

// changeOf finds how the item name last came to be as it is in the domain
// document: new, changed or retired, and the latest released version with the
// earlier text.
func changeOf(doc *bp.Document, name string, head int64, text func(v int64) *bp.Document) (own, kind, c string, base int64, err error) {
	kind, own, now, here := doc.Item(name)
	for v := head; v > 0; v-- {
		old := text(v)
		if old == nil {
			return own, kind, "", 0, fmt.Errorf("version %d of %s is not kept here, so kalka cannot tell since when %s is as it is", v, doc.DomainName(), name)
		}
		k, o, was, had := old.Item(name)
		if had == here && was == now {
			continue
		}
		switch {
		case !here:
			return o, k, bp.CaseRetire, v, nil
		case !had:
			return own, kind, bp.CaseNew, 0, nil
		}
		return own, kind, bp.CaseChange, v, nil
	}
	if !here {
		return own, kind, "", 0, fmt.Errorf("%s has no item %s, and never had", doc.DomainName(), name)
	}
	return own, kind, bp.CaseNew, 0, nil
}

// LinkResult is a link written.
type LinkResult struct {
	Path  string `json:"path"`
	Item  string `json:"item"`
	Case  string `json:"case,omitempty"`
	Plan  string `json:"plan,omitempty"` // its title
	Entry string `json:"entry"`
}

// Link has the domain's owner say that an item changed by hand belongs to an
// approved plan held here; an empty plan takes that away. It is written into
// the domain's log, never into the text.
func (d *Node) Link(path, item, blueprint string) (LinkResult, error) {
	var res LinkResult
	t, head, err := d.ownedDomain(path, "links an item to a plan")
	if err != nil {
		return res, err
	}
	res.Path = t.path
	k, title, err := d.linkOf(t, head, item, blueprint)
	if err != nil {
		return res, err
	}
	res.Plan = title
	e, err := d.addDomainEntry(t, nil, func(doc *bp.Document) (*bp.Entry, error) {
		return bp.NewLink(doc, addr.Canonical(d.self.Email), d.now(), k, d.signerIn(t.h))
	})
	if err != nil {
		return res, err
	}
	res.Item, res.Case, res.Entry = k.Item, k.Case, e.ID
	if !k.Unlinked {
		// The log knows the plan now; it may be built already.
		err = d.sayIfMarked(t, k.Plan, k.On)
	}
	return res, err
}

// linkOf is what Link writes, and the plan's title.
func (d *Node) linkOf(t *domainTarget, head merge.Link, item, blueprint string) (k bp.Link, title string, err error) {
	k = bp.Link{Item: item, On: head.Release.Version}
	if blueprint == "" {
		k.Unlinked = true
		if len(t.doc.FileItems().From(item, 0)) == 0 {
			return k, "", fmt.Errorf("%s belongs to no plan", item)
		}
		return k, "", nil
	}
	b := d.Store.ReadID(blueprint)
	if b == nil {
		if b, err = d.Store.ReadAt(d.resolve(blueprint)); err != nil {
			return k, "", fmt.Errorf("no blueprint %s is held here", blueprint)
		}
	}
	if b.Doc.IsDomain() || b.Doc.Team() == "" {
		return k, "", fmt.Errorf("%s is not a team's blueprint", d.rel(b.Path))
	}
	v, _, err := d.approvedBy(b.Path, b.Doc, false)
	if err != nil {
		return k, "", err
	}
	h, err := d.heldAt(b.Path)
	if err != nil {
		return k, "", err
	}
	k.Owner = d.releasedBy(h, b.Doc, v)
	k.Plan = bp.PlanRef{Team: h.dir.Name, ID: strings.ToLower(b.Doc.KalkaID()), Version: v}
	if k.Item, _, k.Case, k.Base, err = changeOf(t.doc, item, head.Release.Version, d.versionsOf(t)); err != nil {
		return k, "", err
	}
	from := t.doc.FileItems().From(k.Item, 0)
	if n := len(from); n > 0 && from[n-1].Linked && from[n-1].Plan == k.Plan && from[n-1].Case == k.Case && from[n-1].Before() == k.Base {
		return k, "", fmt.Errorf("%s belongs to “%s” already", k.Item, b.Doc.Title())
	}
	return k, b.Doc.Title(), nil
}

// ItemLink is the owner's word for one item: the plan it belongs to, by its
// kalka_id or path, or "" for none.
type ItemLink struct {
	Item string `json:"item"`
	Plan string `json:"plan"`
}

// addLinks writes into t.doc the entries that Link would, for a release to
// carry them: all of them, or an error.
func (d *Node) addLinks(t *domainTarget, links []ItemLink) error {
	if len(links) == 0 {
		return nil
	}
	if !t.doc.IsDomain() {
		return fmt.Errorf("%s is not a domain document", d.rel(t.path))
	}
	head, err := d.ownsDomain(t, "links an item to a plan")
	if err != nil {
		return err
	}
	add := func(e *bp.Entry, err error) error {
		if err != nil {
			return err
		}
		return t.doc.AddEntry(e)
	}
	me := addr.Canonical(d.self.Email)
	for _, l := range links {
		k, _, err := d.linkOf(t, head, l.Item, l.Plan)
		if err == nil {
			err = add(bp.NewLink(t.doc, me, d.now(), k, d.signerIn(t.h)))
		}
		if err == nil && !k.Unlinked && d.isMarked(k.Plan.Team, k.Plan.ID) {
			if err = add(d.saysMarked(t.doc, t.h, k.Plan, k.On)); errors.Is(err, errSaid) {
				err = nil
			}
		}
		if err != nil {
			return fmt.Errorf("%s is not linked to its plan, and nothing is released: %w", l.Item, err)
		}
	}
	return nil
}

// HandEdit is an item that was changed by hand since the last release.
type HandEdit struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Case string `json:"case"`
	// Now and Was are its text and its text in the last release, "" for none.
	Now string `json:"now,omitempty"`
	Was string `json:"was,omitempty"`
	// Plan is the kalka_id of the plan it is linked to, "" for none.
	Plan string `json:"plan,omitempty"`
}

// PlanChoice is an approved plan an item can be linked to.
type PlanChoice struct {
	KalkaID string `json:"kalka_id"`
	Title   string `json:"title"`
	// Adopted: something of it was adopted since the last release.
	Adopted bool `json:"adopted,omitempty"`
}

// DomainEdits are what a release of a domain would carry that no plan
// brought, and the plans it could belong to.
type DomainEdits struct {
	Edits []HandEdit   `json:"edits"`
	Plans []PlanChoice `json:"plans"`
}

// DomainEdits lists the items of the domain at path changed by hand since its
// last release, and the approved plans held here: those adopted into these
// edits, then the others that stand on this domain.
func (d *Node) DomainEdits(path string) (DomainEdits, error) {
	out := DomainEdits{Edits: []HandEdit{}, Plans: []PlanChoice{}}
	t, head, err := d.ownedDomain(path, "releases it")
	if err != nil {
		return out, err
	}
	v := head.Release.Version
	l := t.doc.FileItems()
	adopted := map[string]bool{}
	brought := map[string]bool{}
	for _, s := range t.doc.FileProposals() {
		if s.Decision == nil || s.Stamped > 0 || s.Decision.Founded != "" {
			continue
		}
		for _, it := range s.Decision.Items {
			if it.Adopted {
				brought[bp.PhraseKey(it.As)] = true
				adopted[s.Proposal.SourceID] = !s.Proposal.Direct
			}
		}
	}
	if old := d.versionsOf(t)(v); old != nil {
		names := []string{}
		for _, x := range []*bp.Document{t.doc, old} {
			for _, i := range x.Invariants() {
				names = append(names, i.ID)
			}
			for _, g := range x.Glossary() {
				names = append(names, g.Term)
			}
		}
		seen := map[string]bool{}
		for _, n := range names {
			key := bp.PhraseKey(n)
			kind, _, now, here := t.doc.Item(n)
			k, _, was, had := old.Item(n)
			if seen[key] || brought[key] || here == had && now == was {
				continue
			}
			seen[key] = true
			e := HandEdit{Name: n, Kind: cmp.Or(kind, k), Case: bp.CaseChange, Now: now, Was: was}
			switch {
			case !had:
				e.Case = bp.CaseNew
			case !here:
				e.Case = bp.CaseRetire
			}
			if from := l.From(n, 0); len(from) > 0 {
				if b := from[len(from)-1]; b.Linked && b.Case == e.Case && (e.Case == bp.CaseNew || b.Before() == v) {
					e.Plan = b.Plan.ID
				}
			}
			out.Edits = append(out.Edits, e)
		}
	}
	if len(out.Edits) > 0 {
		out.Plans = d.plansFor(t.doc, adopted)
	}
	return out, nil
}

// PlansFor lists the approved plans an item of the domain at path can be
// linked to.
func (d *Node) PlansFor(path string) ([]PlanChoice, error) {
	t, _, err := d.ownedDomain(path, "links an item to a plan")
	if err != nil {
		return nil, err
	}
	return d.plansFor(t.doc, nil), nil
}

func (d *Node) plansFor(dom *bp.Document, adopted map[string]bool) []PlanChoice {
	out := []PlanChoice{}
	r := d.reading()
	for _, in := range r.all() {
		if in.Team == "" || in.Domain != "" || in.Duplicate || in.ParseError != "" || in.Archived || in.KalkaID == "" {
			continue
		}
		f := r.file(in.Path)
		if f == nil {
			continue
		}
		if a := d.approvalAt(f.Path, f.Doc); a.State != bp.ApprovalApproved && a.State != bp.ApprovalChanged {
			continue
		}
		c := PlanChoice{KalkaID: strings.ToLower(in.KalkaID), Title: cmp.Or(in.Title, in.Rel), Adopted: adopted[strings.ToLower(in.KalkaID)]}
		if c.Adopted || check.StandsOn(f.Doc, r.docsAt(f.Path), dom) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b PlanChoice) int {
		if a.Adopted != b.Adopted {
			if a.Adopted {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return out
}

// goalsOf are the goals of the plan id at version v, for reading beside its
// items; none when it is not here.
func (d *Node) goalsOf(id string, v int64) []GoalText {
	f := d.Store.ReadID(id)
	if f == nil {
		return nil
	}
	doc := f.Doc
	if snap := d.reading().version(f, v); snap != nil {
		doc = snap
	}
	var out []GoalText
	for _, g := range doc.Goals() {
		out = append(out, GoalText{ID: g.ID, Text: g.Text})
	}
	return out
}

// GoalText is a goal of a plan, to read.
type GoalText struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// implementedSince are the plans held that stand on dom and were marked after
// its latest release.
func (r *reading) implementedSince(dom *bp.Document, released string) []Crumb {
	var out []Crumb
	for _, in := range r.all() {
		if in.Implemented == "" || in.Archived || in.Team == "" || in.Duplicate || in.Domain != "" || in.Implemented <= released {
			continue
		}
		if f := r.file(in.Path); f != nil && check.StandsOn(f.Doc, r.docsAt(f.Path), dom) {
			out = append(out, Crumb{KalkaID: in.KalkaID, Rel: in.Rel, Title: cmp.Or(in.Title, in.Rel)})
		}
	}
	slices.SortFunc(out, func(a, b Crumb) int { return strings.Compare(a.Title, b.Title) })
	return out
}

func (d *Node) entryPending(e *bp.Entry, ignored string) *EntryPending {
	out := &EntryPending{Ignored: ignored}
	if k, ok := e.Link(); ok {
		out.Item, out.Undone, out.Plan = k.Item, k.Unlinked, k.Plan.ID
	}
	if x, ok := e.Implemented(); ok {
		out.Undone, out.Plan = x.Withdrawn, x.Plan.ID
	}
	if out.Plan != "" {
		if f := d.Store.ReadID(out.Plan); f != nil {
			out.PlanRel, out.PlanTitle = d.rel(f.Path), f.Doc.Title()
		}
	}
	return out
}
