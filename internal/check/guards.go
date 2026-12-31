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
// answer. Steps of implemented plans are apart: they say what was true when
// their plan was built, and kalka does not know whether the code still does it.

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
	// built: the plan is implemented.
	built bool
}

// Guards reads who guards what in the plans held.
func (s *Standings) Guards() Guards {
	g := Guards{at: map[place][]heldGuard{}}
	for _, h := range s.every() {
		g.add(h, s)
	}
	g.read = s.walked
	return g
}

// Read reports whether the plans were read.
func (g Guards) Read() bool { return g.read }

func (g Guards) add(h Held, s *Standings) {
	_, built := h.Doc.Implemented()
	for _, t := range h.Doc.Traces() {
		if !t.Valid() {
			continue
		}
		for _, n := range t.Nodes {
			if built && !n.Live() {
				continue // the step is gone
			}
			seen := map[place]bool{}
			for _, ref := range n.Guards {
				r, ok := bp.ParseInvRef(ref)
				if !ok {
					continue
				}
				for _, p := range s.placesOf(h, r) {
					if seen[p.place] {
						continue
					}
					seen[p.place] = true
					hg := heldGuard{version: p.version, built: built, Guard: Guard{
						TraceRefNode: bp.TraceRefNode{Trace: t.Index, Node: n.ID, Section: t.Section, Removed: !n.Live()},
						Text:         n.Text, Doc: h.File, KalkaID: h.Doc.KalkaID(), Title: h.Doc.Title(),
					}}
					if hg.Title == "" {
						hg.Title = path.Base(h.File)
					}
					if len(h.Doc.Traces()) > 1 {
						hg.In = t.Where()
					}
					g.at[p.place] = append(g.at[p.place], hg)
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

// placesOf are the invariants of other documents that a reference in the
// plan h names. An invariant a plan brings to a domain or changes there is the
// domain's too, by whichever of its names a step guards it.
func (s *Standings) placesOf(h Held, r bp.InvRef) []landing {
	doc, c := h.Doc, s.context(h)
	changed := func(plan *bp.Document, v *bp.Invariant) []landing { return s.inDomain(plan, v, c) }
	switch {
	case r.Domain == "":
		return changed(doc, doc.Invariant(r.ID))
	case doc.ItemFor(r) != nil:
		return changed(doc, doc.ItemFor(r))
	case r.IsParent():
		for _, a := range slices.Backward(c.Plan) {
			if v := a.Invariant(r.ID); v != nil {
				return append([]landing{{place: placeOf(a, r.ID)}}, changed(a, v)...)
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

// inDomain is the domain's invariant that v, in a for block of plan, brings or
// changes. The domain's log says under which name it was adopted. Else it is
// the one of that name: in the version the plan reads, or in a project folder,
// which has no log.
func (s *Standings) inDomain(plan *bp.Document, v *bp.Invariant, c DomainContext) []landing {
	if v == nil || v.For == "" {
		return nil
	}
	team, name, ok := bp.ParseNode(v.For)
	if !ok {
		return nil
	}
	var version int64
	n, several := c.LookupNode(v.For)
	switch {
	case n != nil:
		team, version = n.Team(), n.DomainVersion()
	case len(several) > 0:
		return nil
	case team == "":
		team = plan.Team() // a subdomain the plan founds
	}
	at := func(id string) landing { return landing{place{team: team, domain: name, id: id}, version} }
	l := s.logOf(team, name, n)
	if l != nil && !l.repo {
		if names := l.AdoptedAs(plan.KalkaID(), v.ID); len(names) > 0 {
			out := make([]landing, len(names))
			for i, id := range names {
				out[i] = at(id)
			}
			return out
		}
	}
	if n != nil && n.Invariant(v.ID) != nil || l != nil && l.repo {
		return []landing{at(v.ID)}
	}
	return nil
}

// Of are the steps of other plans that guard each invariant of doc, by id,
// and those of implemented plans, which guarded it when they were built.
func (g Guards) Of(doc *bp.Document) (now, built map[string][]Guard) {
	now, built = map[string][]Guard{}, map[string][]Guard{}
	if !doc.IsDomain() && doc.KalkaID() == "" {
		return now, built // nothing can name it
	}
	for _, v := range doc.Invariants() {
		for _, s := range g.at[placeOf(doc, v.ID)] {
			if s.version > 0 && doc.DomainVersion() > 0 && s.version != doc.DomainVersion() {
				s.Pinned = bp.AtVersion(doc.DomainName(), s.version)
			}
			if s.built {
				built[v.ID] = append(built[v.ID], s.Guard)
			} else {
				now[v.ID] = append(now[v.ID], s.Guard)
			}
		}
	}
	return now, built
}

// Guardable reports whether a step of another document could name an
// invariant of doc: a domain's, or that of a plan with a kalka_id.
func Guardable(doc *bp.Document) bool {
	return len(doc.Invariants()) > 0 && (doc.IsDomain() || doc.KalkaID() != "")
}

// AddGuards puts the steps of other plans into the rows of doc's own
// invariants, after the document's own steps.
func (g Guards) AddGuards(rows []Row, doc *bp.Document) {
	now, built := g.Of(doc)
	for i := range rows {
		if rows[i].Domain == "" {
			rows[i].GuardedBy = append(rows[i].GuardedBy, now[rows[i].ID]...)
			rows[i].GuardedWhenBuiltBy = built[rows[i].ID]
		}
	}
}
