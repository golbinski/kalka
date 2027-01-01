package check

import (
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// What open plans want of the items of a domain (spec 6.21). Two that want
// different things of one item are both warned (changed-by-two-plans); a rule
// that a plan would change is shown with the planned text where it is read.

// Planned is a plan that would change or retire an item of a domain.
type Planned struct {
	PlanSeen
	// Text is what it would say, "" for a plan that retires it.
	Text string `json:"text,omitempty"`
}

// WouldBe are the open plans that want something else of a domain's item.
type WouldBe struct {
	Changed []Planned `json:"would_be_changed_by,omitempty"`
	Retired []Planned `json:"would_be_retired_by,omitempty"`
}

// wanted is an item of a plan's for blocks.
type wanted struct {
	bp.ProposalItem
	key string // the item, whatever plan names it
	ref string // as the plan names it
	// adopted: the domain's owner took it, and the domain is not released.
	adopted bool
}

// text is what the plan says: a rule's statement or a term's definition.
func (w wanted) text() string {
	if w.Case == bp.CaseRetire {
		return ""
	}
	return statement(w.Text)
}

type heldWanted struct {
	h Held
	wanted
}

func wantedKey(team, domain, kind, name string) string {
	if kind == bp.ItemTerm {
		name = "term " + bp.PhraseKey(name)
	}
	return key(team, domain) + "#" + name
}

// target is the domain that a for block of a plan names, and its node on the
// plan's path, nil for one the plan founds.
func (s *Standings) target(h Held, ref string) (team, name string, node *bp.Document, ok bool) {
	team, name, ok = bp.ParseNode(ref)
	if !ok {
		return "", "", nil, false
	}
	node, _ = s.context(h).LookupNode(ref)
	if team == "" {
		team = h.Doc.Team()
		if node != nil {
			team = node.Team()
		}
	}
	return team, name, node, true
}

// wants are the items of a plan's for blocks that are not settled.
func (s *Standings) wants(h Held) []wanted {
	if h.Doc.IsDomain() {
		return nil
	}
	if _, built := h.Doc.Implemented(); built {
		return nil
	}
	if _, archived := h.Doc.Archived(); archived {
		return nil
	}
	var out []wanted
	for _, f := range h.Doc.ForNodes() {
		team, name, node, ok := s.target(h, f.Ref)
		if !ok {
			continue
		}
		var latest *bp.Document
		if s.ds != nil {
			latest = s.ds.Version(team, name, s.ds.Latest(team, name))
		}
		states := proposalStates(h.Doc, s.ds, team, name, node, s.context(h))
		for _, it := range h.Doc.ProposalItems(f.Ref, node) {
			w := wanted{ProposalItem: it, key: wantedKey(team, name, it.Kind, it.Name), ref: f.Ref + "#" + it.Name}
			if saysAlready(latest, it) || slices.ContainsFunc(out, func(o wanted) bool { return o.key == w.key }) {
				continue
			}
			if p, as := latestFor(states, strings.ToLower(h.Doc.KalkaID()), it.Name, name); p != nil && p.Decision != nil && hashOf(p, as) == it.Hash {
				adopted := p.Decision.Item(as).Adopted
				if !adopted || p.Stamped > 0 {
					continue
				}
				w.adopted = true
			}
			out = append(out, w)
		}
	}
	return out
}

func hashOf(p *bp.ProposalState, name string) string {
	for _, it := range p.Proposal.Items {
		if it.Name == name {
			return it.Hash
		}
	}
	return ""
}

// saysAlready reports that the domain is as the item wants it.
func saysAlready(dom *bp.Document, it bp.ProposalItem) bool {
	if dom == nil {
		return false
	}
	_, _, text, ok := dom.Item(it.Name)
	if it.Case == bp.CaseRetire {
		return !ok
	}
	return ok && text == it.Text
}

// wantedOf are the plans held that want something of an item.
func (s *Standings) wantedOf(key string) []heldWanted {
	if s.wanted == nil {
		s.wanted = map[string][]heldWanted{}
		for _, h := range s.every() {
			for _, w := range s.wants(h) {
				s.wanted[w.key] = append(s.wanted[w.key], heldWanted{h, w})
			}
		}
	}
	return s.wanted[key]
}

// samePlan reports that two documents are one plan: the one looked at may have
// been read twice.
func samePlan(a, b *bp.Document) bool {
	if a == b {
		return true
	}
	if a.KalkaID() == "" || b.KalkaID() == "" {
		return a.KalkaID() == b.KalkaID() && a.Rev() == b.Rev()
	}
	return strings.EqualFold(a.KalkaID(), b.KalkaID())
}

// above reports that a is a plan node above h.
func (s *Standings) above(a *bp.Document, h Held) bool {
	return slices.ContainsFunc(s.context(h).Plan, func(p *bp.Document) bool { return samePlan(p, a) })
}

func (w heldWanted) planned() Planned {
	return Planned{PlanSeen: seen(w.h), Text: w.text()}
}

func (b *WouldBe) add(w heldWanted) {
	if w.Case == bp.CaseRetire {
		b.Retired = append(b.Retired, w.planned())
	} else {
		b.Changed = append(b.Changed, w.planned())
	}
}

// None reports that no plan wants anything else.
func (b WouldBe) None() bool { return len(b.Changed) == 0 && len(b.Retired) == 0 }

// WouldBe are the open plans that would change or retire an item of dom. To
// reader, when it has a document, neither its own changes are listed nor those
// of the plans above it, and now is the text it reads; "" is the domain's.
func (s *Standings) WouldBe(dom *bp.Document, name, now string, reader Held) WouldBe {
	var out WouldBe
	kind, own, text, ok := dom.Item(name)
	if !ok {
		return out
	}
	if now == "" {
		now = statement(text)
	}
	for _, w := range s.wantedOf(wantedKey(dom.Team(), dom.DomainName(), kind, own)) {
		if reader.Doc != nil && (samePlan(w.h.Doc, reader.Doc) || s.above(w.h.Doc, reader)) {
			continue
		}
		if !w.adopted && (w.Case == bp.CaseRetire || w.text() != now) {
			out.add(w)
		}
	}
	return out
}

// Others are the open plans that want something else of an item than a
// proposal to dom does; source is the kalka_id of the plan proposed.
func (s *Standings) Others(dom *bp.Document, source string, it bp.ProposalItem) WouldBe {
	from := Held{}
	for _, h := range s.every() {
		if source != "" && strings.EqualFold(h.Doc.KalkaID(), source) {
			from = h
		}
	}
	return s.others(from, wanted{ProposalItem: it, key: wantedKey(dom.Team(), dom.DomainName(), it.Kind, it.Name)})
}

// others are the open plans, no relative of h, that want something else of w.
func (s *Standings) others(h Held, w wanted) WouldBe {
	var out WouldBe
	for _, o := range s.wantedOf(w.key) {
		if h.Doc != nil && (samePlan(o.h.Doc, h.Doc) || s.above(o.h.Doc, h) || s.above(h.Doc, o.h)) {
			continue
		}
		if (o.Case == bp.CaseRetire) != (w.Case == bp.CaseRetire) || o.text() != w.text() {
			out.add(o)
		}
	}
	return out
}

// twoPlans is changed-by-two-plans: another open plan wants something else of
// an item that doc changes, brings or retires.
func (s *Standings) twoPlans(h Held) []bp.Problem {
	if len(h.Doc.ForNodes()) == 0 {
		return nil
	}
	var out []bp.Problem
	for _, w := range s.wants(h) {
		add := func(p Planned, what string) {
			pr := bp.NewProblem(rules.ChangedByTwoPlans, itemLine(h.Doc, w.ProposalItem), fmt.Sprintf("%q %s. Only one can hold: agree on one text, or archive one of the plans", p.Title, what))
			pr.Node = w.Name
			if w.Kind == bp.ItemInvariant {
				pr.Traits |= rules.Invariants
			}
			out = append(out, pr)
		}
		b := s.others(h, w)
		for _, p := range b.Changed {
			to := strings.TrimSuffix(p.Text, ".")
			switch w.Case {
			case bp.CaseRetire:
				add(p, "changes "+w.ref+", which this plan retires, to: "+to)
			case bp.CaseNew:
				add(p, "also brings "+w.ref+", as: "+to)
			default:
				add(p, "also changes "+w.ref+", to: "+to)
			}
		}
		for _, p := range b.Retired {
			add(p, "retires "+w.ref+", which this plan changes")
		}
	}
	return out
}

// guardsChanging is guards-changing-rule: a step guards a rule of a domain
// that another open plan would change. A rule that doc changes too is for
// changed-by-two-plans.
func (s *Standings) guardsChanging(h Held) []bp.Problem {
	c := s.context(h)
	var out []bp.Problem
	for _, t := range h.Doc.Traces() {
		if !t.Valid() {
			continue
		}
		for _, n := range t.Nodes {
			if !n.Live() {
				continue
			}
			for _, ref := range n.Guards {
				r, ok := bp.ParseInvRef(ref)
				if !ok || r.Domain == "" || h.Doc.ItemFor(r) != nil {
					continue
				}
				for _, l := range s.placesOf(h, r) {
					dom := c.nodes[key(l.team, l.domain)]
					if l.domain == "" || dom == nil {
						continue
					}
					now := ""
					if up, _ := c.changedAbove(bp.InvRef{Team: l.team, Domain: l.domain, ID: l.id}); up != nil {
						now = up.Statement
					}
					b := s.WouldBe(dom, l.id, now, h)
					add := func(p Planned, what string) {
						pr := bp.NewProblem(rules.GuardsChangingRule, n.Line, fmt.Sprintf("step %s: guards %s, which %q would %s", n.ID, ref, p.Title, what))
						pr.Node = n.ID
						out = append(out, pr)
					}
					for _, p := range b.Changed {
						add(p, "change to: "+p.Text)
					}
					for _, p := range b.Retired {
						add(p, "retire")
					}
				}
			}
		}
	}
	return out
}

// planned are the findings about what other open plans want.
func (s *Standings) planned(doc *bp.Document, docs Docs) []bp.Problem {
	if doc.IsDomain() {
		return nil
	}
	if _, built := doc.Implemented(); built {
		return nil
	}
	if _, archived := doc.Archived(); archived {
		return nil
	}
	h := Held{Doc: doc, Docs: docs}
	return append(s.twoPlans(h), s.guardsChanging(h)...)
}
