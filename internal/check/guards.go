package check

import (
	"path"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// Who guards an invariant (spec 6.15): the steps of the document itself, and
// those of the other plans held, each read against its own domain path and
// the plan nodes above it. The command, the page and the graph read this one
// answer.

// Guard is a step that guards an invariant.
type Guard struct {
	bp.TraceRefNode
	Text string `json:"text,omitempty"`
	// Doc is, for a step of another plan, where that plan is held: relative
	// to the folder in the app, to the working directory on the command
	// line. The fields below are set with it.
	Doc     string `json:"doc,omitempty"`
	KalkaID string `json:"kalka_id,omitempty"`
	Title   string `json:"title,omitempty"`
	// In names the trace, for a plan with several.
	In string `json:"in,omitempty"`
	// Pinned is the version of the domain that plan reads, such as loans@v1,
	// when it is not the one shown.
	Pinned string `json:"pinned,omitempty"`
}

// Held is a plan held beside the document looked at.
type Held struct {
	Doc *bp.Document
	// File is where it is held, as Filer says it.
	File string
	// Docs finds the plan nodes above it.
	Docs Docs
}

// Planner lists the plans held: no domain document, no duplicate and none
// that is archived or implemented. read is false when no place was read that would hold
// them, so that nobody takes an empty list for an answer.
type Planner interface {
	Plans() (plans []Held, read bool)
}

// plansOf is what docs lists as a Planner; nothing read when it is none.
func plansOf(docs Docs) ([]Held, bool) {
	if p, ok := docs.(Planner); ok {
		return p.Plans()
	}
	return nil, false
}

// place is an invariant of one document: a domain node by its team and name,
// or a plan node by its kalka_id.
type place struct {
	team, domain string
	plan         string
	id           string
}

func placeOf(d *bp.Document, id string) place {
	if d.IsDomain() {
		return place{team: d.Team(), domain: d.DomainName(), id: id}
	}
	return place{plan: strings.ToLower(d.KalkaID()), id: id}
}

// Guards are the steps of the plans held, by the invariant of another
// document each guards.
type Guards struct {
	read bool
	at   map[place][]heldGuard
}

type heldGuard struct {
	Guard
	// version is that of the domain the plan reads, 0 for none.
	version int64
}

// FindGuards reads the plans docs lists. ds gives the domains they pin.
func FindGuards(ds Domains, docs Docs) Guards {
	plans, read := plansOf(docs)
	g := Guards{read: read, at: map[place][]heldGuard{}}
	slices.SortStableFunc(plans, func(a, b Held) int { return strings.Compare(a.File, b.File) })
	for _, h := range plans {
		g.add(h, ds)
	}
	return g
}

// Read reports whether the plans were read.
func (g Guards) Read() bool { return g.read }

func (g Guards) add(h Held, ds Domains) {
	var c DomainContext
	resolved := false
	for _, t := range h.Doc.Traces() {
		if !t.Valid() {
			continue
		}
		for _, n := range t.Nodes {
			seen := map[place]bool{}
			for _, ref := range n.Guards {
				r, ok := bp.ParseInvRef(ref)
				if !ok {
					continue
				}
				if !resolved {
					c, resolved = domainContext(h.Doc, ds, h.Docs), true
				}
				for _, p := range placesOf(h.Doc, r, c) {
					if seen[p.place] {
						continue
					}
					seen[p.place] = true
					s := heldGuard{version: p.version, Guard: Guard{
						TraceRefNode: bp.TraceRefNode{Trace: t.Index, Node: n.ID, Section: t.Section, Removed: !n.Live()},
						Text:         n.Text, Doc: h.File, KalkaID: h.Doc.KalkaID(), Title: h.Doc.Title(),
					}}
					if s.Title == "" {
						s.Title = path.Base(h.File)
					}
					if len(h.Doc.Traces()) > 1 {
						s.In = t.Where()
					}
					g.at[p.place] = append(g.at[p.place], s)
				}
			}
		}
	}
}

// landing is an invariant a reference names in another document, with the
// version of a domain node.
type landing struct {
	place
	version int64
}

// placesOf are the invariants of other documents that a reference in doc
// names. An invariant a plan changes for a domain is the domain's too, by
// whichever of its names a step guards it.
func placesOf(doc *bp.Document, r bp.InvRef, c DomainContext) []landing {
	// changed is the domain's invariant that v of a plan changes.
	changed := func(v *bp.Invariant) []landing {
		if v == nil || v.For == "" {
			return nil
		}
		if n, _ := c.LookupNode(v.For); n != nil && n.Invariant(v.ID) != nil {
			return []landing{{placeOf(n, v.ID), n.DomainVersion()}}
		}
		return nil
	}
	switch {
	case r.Domain == "":
		return changed(doc.Invariant(r.ID))
	case doc.ItemFor(r) != nil:
		return changed(doc.ItemFor(r))
	case r.IsParent():
		for _, a := range slices.Backward(c.Plan) {
			if v := a.Invariant(r.ID); v != nil {
				return append([]landing{{place: placeOf(a, r.ID)}}, changed(v)...)
			}
		}
		return nil
	}
	n, several := c.Lookup(r.Team, r.Domain)
	if n == nil && len(several) == 0 {
		// The version the plan pins is not kept here, but it says which
		// domain it means.
		var pins []landing
		for _, p := range c.Paths {
			if m := p.Missing; m != nil && m.Domain == r.Domain && (r.Team == "" || r.Team == m.Team) {
				pins = append(pins, landing{place{team: m.Team, domain: m.Domain, id: r.ID}, m.Version})
			}
		}
		if len(pins) == 1 {
			return pins
		}
	}
	if n != nil {
		out := []landing{{placeOf(n, r.ID), n.DomainVersion()}}
		if _, by := c.changedAbove(r); by != nil {
			out = append(out, landing{place: placeOf(by, r.ID)})
		}
		return out
	}
	return nil
}

// Of are the steps of other plans that guard each invariant of doc, by id.
func (g Guards) Of(doc *bp.Document) map[string][]Guard {
	out := map[string][]Guard{}
	if !doc.IsDomain() && doc.KalkaID() == "" {
		return out // nothing can name it
	}
	for _, v := range doc.Invariants() {
		for _, s := range g.at[placeOf(doc, v.ID)] {
			if s.version > 0 && doc.DomainVersion() > 0 && s.version != doc.DomainVersion() {
				s.Pinned = bp.AtVersion(doc.DomainName(), s.version)
			}
			out[v.ID] = append(out[v.ID], s.Guard)
		}
	}
	return out
}

// Guardable reports whether a step of another document could name an
// invariant of doc: a domain's, or that of a plan with a kalka_id.
func Guardable(doc *bp.Document) bool {
	return len(doc.Invariants()) > 0 && (doc.IsDomain() || doc.KalkaID() != "")
}

// AddGuards puts the steps of other plans into the rows of doc's own
// invariants, after the document's own steps.
func (g Guards) AddGuards(rows []Row, doc *bp.Document) {
	of := g.Of(doc)
	for i := range rows {
		if rows[i].Domain == "" {
			rows[i].GuardedBy = append(rows[i].GuardedBy, of[rows[i].ID]...)
		}
	}
}
