package check

import (
	"fmt"
	"path"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// Standing of a domain's items (spec 6.21): which plans brought and changed
// each, and whether the code keeps it yet. In a team it is read from the
// domain's review log. In a project folder there is no log: a rule goes into
// the domain with the code, so nothing is pending, and the plans are found by
// their for blocks.

// EveryPlan lists the plans held: no domain document, no duplicate and none
// that is archived. read is false when no place was read that would hold
// them, so that nobody takes an empty list for an answer.
type EveryPlan interface {
	EveryPlan() (plans []Held, read bool)
}

// PlanSeen names a plan as a reader can find it. Title and Doc, where it is
// held, are empty when it is not here.
type PlanSeen struct {
	KalkaID string `json:"kalka_id,omitempty"`
	Team    string `json:"team,omitempty"`
	Version int64  `json:"version,omitempty"`
	Title   string `json:"title,omitempty"`
	Doc     string `json:"doc,omitempty"`
}

// Name is the plan in a sentence.
func (p PlanSeen) Name() string {
	if p.Title != "" {
		return "“" + p.Title + "”"
	}
	return "a plan of " + p.Team + " that is not here (" + p.KalkaID[:min(8, len(p.KalkaID))] + ")"
}

// Pending is an item whose text the code does not keep yet.
type Pending struct {
	// Case is new, change or retire.
	Case string   `json:"case"`
	Plan PlanSeen `json:"plan"`
	// Until is what holds until the plan is implemented, for a changed or
	// retired item; NotHere names the domain's version that has it when
	// that is not here.
	Until   string `json:"until,omitempty"`
	NotHere int64  `json:"until_not_here,omitempty"`
}

// Text says it in words.
func (p Pending) Text() string {
	s := "pending implementation"
	if p.Case == bp.CaseRetire {
		s = "retirement pending implementation"
	}
	s += ", by " + p.Plan.Name()
	switch {
	case p.Until != "":
		s += "; until then: " + p.Until
	case p.NotHere > 0:
		s += fmt.Sprintf("; until then the text of version %d holds, which is not here", p.NotHere)
	}
	return s
}

// Origin is a plan that brought, changed or retired an item.
type Origin struct {
	PlanSeen
	// Case is "" in a project folder, where only the for block is known.
	Case string `json:"case,omitempty"`
	// Linked: added by the domain's owner at the adoption, so it is in none
	// of the plan's for blocks.
	Linked bool `json:"linked,omitempty"`
	// Implemented is when the plan was marked, "" while it is not.
	Implemented string `json:"implemented,omitempty"`
}

// Standing is what is known of one item beyond its text.
type Standing struct {
	Pending *Pending `json:"pending,omitempty"`
	From    []Origin `json:"from,omitempty"`
	WouldBe
}

// Retired is an item the domain has no more, while the code still keeps it.
type Retired struct {
	Kind    string  `json:"kind,omitempty"`
	Name    string  `json:"name"`
	Pending Pending `json:"pending"`
}

// Standings reads the standing of the items of domains, and who guards them
// (Guards). It reads each plan and each log once, so one serves one answer.
type Standings struct {
	ds   Domains
	docs Docs
	logs map[string]*domainLog
	all  []Held
	// read: every was asked; walked: a place was read that holds plans.
	read, walked bool
	contexts     map[*bp.Document]DomainContext
	blocks       map[*bp.Document]map[string][]Origin
	// wanted is what the open plans want, by item; nil before it was read.
	wanted map[string][]heldWanted
}

type domainLog struct {
	bp.ItemLog
	// repo: the domain is a project folder's, and has no log.
	repo bool
}

// NewStandings reads the logs that ds knows, and the plans of docs.
func NewStandings(ds Domains, docs Docs) *Standings {
	return &Standings{ds: ds, docs: docs, logs: map[string]*domainLog{}, contexts: map[*bp.Document]DomainContext{}, blocks: map[*bp.Document]map[string][]Origin{}}
}

func (s *Standings) log(dom *bp.Document) *domainLog {
	return s.logOf(dom.Team(), dom.DomainName(), dom)
}

// logOf is the log of the domain team/name, read from dom when no live
// document of it is here; nil when dom is nil too.
func (s *Standings) logOf(team, name string, dom *bp.Document) *domainLog {
	k := team + "/" + name
	if l, ok := s.logs[k]; ok {
		return l
	}
	if logs, ok := s.ds.(Logs); ok {
		if d := logs.DomainLog(team, name); d != nil {
			dom = d
		}
	}
	if dom == nil {
		return nil
	}
	l := &domainLog{ItemLog: dom.FileItems(), repo: dom.Team() == "" && len(dom.FileReleases()) == 0}
	s.logs[k] = l
	return l
}

// known puts in what doc is read against, when it was worked out already.
func (s *Standings) known(doc *bp.Document, c DomainContext) { s.contexts[doc] = c }

// context is what a plan held is read against.
func (s *Standings) context(h Held) DomainContext {
	c, ok := s.contexts[h.Doc]
	if !ok {
		c = domainContext(h.Doc, s.ds, h.Docs)
		s.contexts[h.Doc] = c
	}
	return c
}

func (s *Standings) plan(p bp.PlanRef) PlanSeen {
	out := PlanSeen{KalkaID: p.ID, Team: p.Team, Version: p.Version}
	if s.docs == nil {
		return out
	}
	if d := s.docs.ByID(p.ID); d != nil {
		out.Title = d.Title()
		if f, ok := s.docs.(Filer); ok {
			out.Doc = f.File(d)
		}
		if out.Title == "" {
			out.Title = path.Base(out.Doc)
		}
	}
	return out
}

// Of is the standing of the item name of dom at version at: 0 for the
// document as it stands, with the edits not released.
func (s *Standings) Of(dom *bp.Document, name string, at int64) Standing {
	if dom == nil || !dom.IsDomain() {
		return Standing{}
	}
	l := s.log(dom)
	if l.repo {
		return Standing{From: s.byBlock(dom, name)}
	}
	var out Standing
	for _, b := range l.From(name, at) {
		out.From = append(out.From, Origin{PlanSeen: s.plan(b.Plan), Case: b.Case, Linked: b.Linked, Implemented: b.Implemented})
	}
	if p := l.Pending(name, at, true, s.versions(dom)); p != nil {
		out.Pending = s.pending(p)
	}
	return out
}

func (s *Standings) versions(dom *bp.Document) func(int64) *bp.Document {
	return func(v int64) *bp.Document {
		if s.ds == nil {
			return nil
		}
		return s.ds.Version(dom.Team(), dom.DomainName(), v)
	}
}

func (s *Standings) pending(p *bp.Pending) *Pending {
	out := &Pending{Case: p.Case, Plan: s.plan(p.Plan), Until: statement(p.Until)}
	if p.Until == "" {
		out.NotHere = p.UntilVersion
	}
	return out
}

// statement is an item's text without its keyword and name, its first line.
func statement(item string) string {
	first, _, _ := strings.Cut(item, "\n")
	_, text, _ := strings.Cut(first, ": ")
	return text
}

// Retired are the items that dom has no more at version at, and whose plan is
// not implemented yet.
func (s *Standings) Retired(dom *bp.Document, at int64) []Retired {
	if dom == nil || !dom.IsDomain() {
		return nil
	}
	l := s.log(dom)
	var out []Retired
	for _, name := range l.Names() {
		if _, _, _, here := dom.Item(name); here {
			continue
		}
		p := l.Pending(name, at, false, s.versions(dom))
		if p == nil {
			continue
		}
		r := Retired{Name: name, Pending: *s.pending(p)}
		if d := s.versions(dom)(p.UntilVersion); d != nil {
			if kind, own, _, ok := d.Item(name); ok {
				r.Kind, r.Name = kind, own
			}
		}
		out = append(out, r)
	}
	return out
}

// every are the plans held, implemented ones too, read once.
func (s *Standings) every() []Held {
	if !s.read {
		s.read = true
		if e, ok := s.docs.(EveryPlan); ok {
			s.all, s.walked = e.EveryPlan()
		}
		slices.SortStableFunc(s.all, func(a, b Held) int { return strings.Compare(a.File, b.File) })
	}
	return s.all
}

// forDomain are the for nodes of a plan that name dom.
func (s *Standings) forDomain(h Held, dom *bp.Document) []bp.Retire {
	if h.Doc.IsDomain() || len(h.Doc.ForNodes()) == 0 {
		return nil
	}
	var out []bp.Retire
	for _, f := range h.Doc.ForNodes() {
		if team, name, _, ok := s.target(h, f.Ref); ok && name == dom.DomainName() && team == dom.Team() {
			out = append(out, f)
		}
	}
	return out
}

func seen(h Held) PlanSeen {
	p := PlanSeen{KalkaID: h.Doc.KalkaID(), Team: h.Doc.Team(), Version: h.Doc.DomainVersion(), Title: h.Doc.Title(), Doc: h.File}
	if p.Title == "" {
		p.Title = path.Base(h.File)
	}
	return p
}

func implementedAt(d *bp.Document) string {
	if t, ok := d.Implemented(); ok {
		return t.UTC().Format(bp.TimeLayout)
	}
	return ""
}

// byBlock are the plans of a project folder whose for block has the item with
// the text the domain has: those built in order, then the others.
func (s *Standings) byBlock(dom *bp.Document, name string) []Origin {
	_, own, text, ok := dom.Item(name)
	if !ok {
		return nil
	}
	blocks, read := s.blocks[dom]
	if !read {
		blocks = map[string][]Origin{}
		for _, h := range s.every() {
			has := map[string]bool{}
			for _, f := range s.forDomain(h, dom) {
				for _, it := range h.Doc.ProposalItems(f.Ref, dom) {
					if k := it.Name + "\n" + it.Text; !has[k] {
						has[k] = true
						blocks[k] = append(blocks[k], Origin{PlanSeen: seen(h), Implemented: implementedAt(h.Doc)})
					}
				}
			}
		}
		for _, out := range blocks {
			slices.SortStableFunc(out, func(a, b Origin) int {
				if (a.Implemented == "") != (b.Implemented == "") {
					return strings.Compare(b.Implemented, a.Implemented)
				}
				return strings.Compare(a.Implemented, b.Implemented)
			})
		}
		s.blocks[dom] = blocks
	}
	return slices.Clone(blocks[own+"\n"+text])
}

// StandsOn reports whether doc names dom or a domain below it, itself or
// through the plans above it.
func StandsOn(doc *bp.Document, docs Docs, dom *bp.Document) bool {
	above, _, _ := PlanPath(doc, docs)
	for _, p := range append(above, doc) {
		for _, r := range p.DomainRefsNamed() {
			if r.Team == dom.Team() && (r.Domain == dom.DomainName() || strings.HasPrefix(r.Domain, dom.DomainName()+".")) {
				return true
			}
		}
	}
	return false
}

// ImplementedPlans are the implemented plans held that stand below dom, or
// whose for blocks name it, the latest first.
func (s *Standings) ImplementedPlans(dom *bp.Document) []Origin {
	var out []Origin
	for _, h := range s.every() {
		if at := implementedAt(h.Doc); at != "" && (StandsOn(h.Doc, h.Docs, dom) || len(s.forDomain(h, dom)) > 0) {
			out = append(out, Origin{PlanSeen: seen(h), Implemented: at})
		}
	}
	slices.SortStableFunc(out, func(a, b Origin) int { return strings.Compare(b.Implemented, a.Implemented) })
	return out
}

// OfTerms is the standing of the domains' terms in g, by <domain>#<term>; the
// document's own, when it is a domain, at version at.
func (s *Standings) OfTerms(doc *bp.Document, g Glossary, c DomainContext, at int64) map[string]Standing {
	out := map[string]Standing{}
	for _, t := range g.Terms {
		if t.Domain == "" {
			continue
		}
		n, _ := c.LookupNode(t.Domain)
		if n == nil {
			continue
		}
		v := n.DomainVersion()
		if doc.IsDomain() && n.DomainName() == doc.DomainName() && n.Team() == doc.Team() {
			n, v = doc, at
		}
		st := s.Of(n, t.Term, v)
		switch {
		case !doc.IsDomain():
			st.WouldBe = s.WouldBe(n, t.Term, "", Held{Doc: doc, Docs: s.docs})
		case at == 0:
			st.WouldBe = s.WouldBe(n, t.Term, "", Held{})
		}
		if st.Pending != nil || len(st.From) > 0 || !st.None() {
			out[t.Domain+"#"+t.Term] = st
		}
	}
	return out
}
