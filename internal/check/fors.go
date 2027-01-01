package check

// What a blueprint does to its domains (docs/language.md): for blocks,
// changed items and retires, checked against the domain path; and the
// plan's own words, a leaf below the path.

import (
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// defined is where a word of the knowledge path is defined, and how.
type defined struct {
	where string // node#term, or the plan node's title
	term  bp.Term
}

// repeats reports a term that says nothing more than of does: the same
// word and definition, and no form, alias or see that of lacks (term-repeated).
func repeats(t, of bp.Term) bool {
	return bp.PhraseKey(t.Term) == bp.PhraseKey(of.Term) && bp.PhraseKey(t.Definition) == bp.PhraseKey(of.Definition) && adds(t, of) == ""
}

// adds is the first form, alias or see of t that of lacks, as its line, or "".
func adds(t, of bp.Term) string {
	for _, l := range []struct {
		keyword  string
		has, had []string
	}{{"form", t.Forms, of.Forms}, {"alias", t.Aliases, of.Aliases}, {"see", t.See, of.See}} {
		for _, v := range l.has {
			if !slices.ContainsFunc(l.had, func(o string) bool { return bp.PhraseKey(o) == bp.PhraseKey(v) }) {
				return l.keyword + " " + v
			}
		}
	}
	return ""
}

// adding is the word term-redefined opens with where t only adds to of: what
// it adds, which would be lost.
func adding(t, of bp.Term) string {
	if x := adds(t, of); x != "" && bp.PhraseKey(t.Term) == bp.PhraseKey(of.Term) && bp.PhraseKey(t.Definition) == bp.PhraseKey(of.Definition) {
		return x
	}
	return ""
}

// pathWords maps each word (term, form, alias) defined on the knowledge
// path to where: the domain paths when complete, then the plan nodes
// above.
func pathWords(c DomainContext) map[string]defined {
	out := map[string]defined{}
	put := func(where string, t bp.Term) {
		for _, ph := range append(append([]string{t.Term}, t.Forms...), t.Aliases...) {
			if _, ok := out[bp.PhraseKey(ph)]; !ok {
				out[bp.PhraseKey(ph)] = defined{where, t}
			}
		}
	}
	if c.Complete() {
		for _, p := range c.Paths {
			for i := range p.Nodes {
				n, superseded := c.readAt(p, i)
				if superseded {
					continue // its words come with the path that has the newer
				}
				for _, t := range n.Glossary() {
					put(c.label(p.Refs[i].Team, n.DomainName())+"#"+t.Term, t)
				}
			}
		}
	}
	for _, d := range c.Plan {
		for _, t := range d.Glossary() {
			put(fmt.Sprintf("%q, a plan node above", d.Title()), t)
		}
	}
	return out
}

// forProblems are term-redefined for the plan's own words, for-off-path and
// retires-unknown-item, and the for-item-effect label of each for item, run
// when every node on the paths is here. held, when set, tells a new child of
// a path node, which the plan founds, from a node that exists but is off the
// path.
func forProblems(doc *bp.Document, c DomainContext, held Domains) []bp.Problem {
	if doc.IsDomain() {
		return nil
	}
	var out []bp.Problem
	add := func(rule string, line int, node, format string, a ...any) {
		p := bp.NewProblem(rule, line, fmt.Sprintf(format, a...))
		p.Node = node
		out = append(out, p)
	}
	words := pathWords(c)
	for _, t := range doc.Glossary() {
		if t.For != "" {
			continue // a change of a path word, or a new one
		}
		for _, ph := range append(append([]string{t.Term}, t.Forms...), t.Aliases...) {
			w, ok := words[bp.PhraseKey(ph)]
			switch {
			case !ok:
				continue
			case repeats(t, w.term):
				add(rules.TermRepeated, t.Line, t.Term, "glossary, %s: %s defines it the same way; the entry here adds nothing and can go", t.Term, w.where)
			case adding(t, w.term) != "" && strings.Contains(w.where, "#"):
				add(rules.TermRedefined, t.Line, t.Term, "glossary, %s: %s defines it the same way, and %s here has no effect; write the entry in a block for %s, which changes the domain's", t.Term, w.where, adding(t, w.term), strings.SplitN(w.where, "#", 2)[0])
			case adding(t, w.term) != "":
				add(rules.TermRedefined, t.Line, t.Term, "glossary, %s: %s defines it the same way, and %s here has no effect; add it to the entry there", t.Term, w.where, adding(t, w.term))
			case strings.Contains(w.where, "#"):
				add(rules.TermRedefined, t.Line, t.Term, "glossary, %s: %q is already defined on the domain path, as %s; the plan's own words only add: use that word, use another, or change it in a block for %s", t.Term, ph, w.where, strings.SplitN(w.where, "#", 2)[0])
			default:
				add(rules.TermRedefined, t.Line, t.Term, "glossary, %s: %q is already defined by %s; a story only adds words to its epic's: use that word, or another", t.Term, ph, w.where)
			}
			break
		}
	}
	if len(c.Paths) == 0 || !c.Complete() {
		return out
	}
	offPath := map[string]bool{}
	for _, f := range doc.ForNodes() {
		team, name, _ := bp.ParseNode(f.Ref)
		n, amb := c.Lookup(team, name)
		if amb != nil {
			add(rules.DomainNeedsTeam, f.Line, f.Ref, "%s", ambiguous("for "+f.Ref, amb, ""))
			continue
		}
		if n != nil {
			continue
		}
		if up := c.FoundingParent(team, name); up != nil {
			own := team
			if own == "" {
				own = doc.Team()
			}
			if own == "" {
				own = up.Team()
			}
			if own == "" && held != nil && held.Version("", name, 0) != nil {
				offPath[f.Ref] = true
				add(rules.ForOffPath, f.Line, f.Ref, "for %s: %s exists here but is not on the domain path %s, so this would found it again; add it to the top-level blueprint's kalka_parent", f.Ref, name, pathList(c))
				continue
			}
			latest := func(t string) int64 {
				if held == nil {
					return 0
				}
				return held.Latest(t, name)
			}
			if v := latest(own); v > 0 {
				offPath[f.Ref] = true
				add(rules.ForOffPath, f.Line, f.Ref, "for %s: %s/%s exists (v%d) but is not on the domain path %s, so this would found it again; add its pin to the top-level blueprint's kalka_parent", f.Ref, own, name, v, pathList(c))
			} else if v := latest(up.Team()); team == "" && v > 0 {
				offPath[f.Ref] = true
				add(rules.ForOffPath, f.Line, f.Ref, "for %s: %s/%s exists (v%d) but is not on the domain path %s; add its pin to the top-level blueprint's kalka_parent, or write for %s/%s to found another one in %s", f.Ref, up.Team(), name, v, pathList(c), own, name, own)
			}
			continue // else a new child of a node on the path: founding it
		}
		add(rules.ForOffPath, f.Line, f.Ref, "for %s: no node of that name is on the domain path %s, nor is it a new child of one; add its domain to the top-level blueprint's kalka_parent", f.Ref, pathList(c))
	}
	// Each for item, labelled with what it does to the node (for-item-effect), and
	// retires naming nothing (retires-unknown-item).
	for _, f := range doc.ForNodes() {
		if offPath[f.Ref] {
			continue // for-off-path said it; there is no version to label against
		}
		node, _ := c.LookupNode(f.Ref)
		_, name, _ := bp.ParseNode(f.Ref)
		for _, v := range doc.Invariants() {
			if v.For != f.Ref {
				continue
			}
			if o := nodeInvariant(node, v.ID); o != nil {
				add(rules.ForItemEffect, v.Line, v.ID, "invariant %s changes %s#%s, which says: %s", v.ID, name, v.ID, o.Statement)
			} else {
				add(rules.ForItemEffect, v.Line, v.ID, "invariant %s is new in %s", v.ID, name)
			}
		}
		for _, t := range doc.Glossary() {
			if t.For != f.Ref {
				continue
			}
			if o := nodeTerm(node, t.Term); o != nil {
				add(rules.ForItemEffect, t.Line, t.Term, "term %s changes %s#%s, which says: %s", t.Term, name, o.Term, o.Definition)
			} else {
				add(rules.ForItemEffect, t.Line, t.Term, "term %s is new in %s", t.Term, name)
			}
		}
		for _, x := range doc.Retires() {
			if x.For != f.Ref {
				continue
			}
			switch {
			case node == nil:
				add(rules.RetiresUnknownItem, x.Line, x.Ref, "retires %s: %s is not on the domain path %s, so it has nothing to remove", x.Ref, f.Ref, pathList(c))
			case x.Block == bp.InvariantsInfo && node.Invariant(x.Ref) == nil:
				add(rules.RetiresUnknownItem, x.Line, x.Ref, "retires %s: %s has no invariant %s at the version on the path", x.Ref, name, x.Ref)
			case x.Block == bp.InvariantsInfo:
				add(rules.ForItemEffect, x.Line, x.Ref, "retires %s#%s, which says: %s", name, x.Ref, node.Invariant(x.Ref).Statement)
			case nodeTerm(node, x.Ref) == nil:
				add(rules.RetiresUnknownItem, x.Line, x.Ref, "retires %s: %s has no term %s at the version on the path", x.Ref, name, x.Ref)
			default:
				t := nodeTerm(node, x.Ref)
				add(rules.ForItemEffect, x.Line, x.Ref, "retires %s#%s, which says: %s", name, t.Term, t.Definition)
			}
		}
	}
	return out
}

// nodeInvariant is node's invariant id, or nil; node may be nil.
func nodeInvariant(node *bp.Document, id string) *bp.Invariant {
	if node == nil {
		return nil
	}
	return node.Invariant(id)
}

// nodeTerm is node's term named term, or nil; node may be nil.
func nodeTerm(node *bp.Document, term string) *bp.Term {
	if node == nil {
		return nil
	}
	for _, t := range node.Glossary() {
		if bp.PhraseKey(t.Term) == bp.PhraseKey(term) {
			return &t
		}
	}
	return nil
}

// ItemKind is what a blueprint's invariant does to the node its block is
// for, read against the domain path: local, new or changed.
func ItemKind(v bp.Invariant, c DomainContext) string {
	node, _ := c.LookupNode(v.For)
	return bp.ItemKind(v.For, nodeInvariant(node, v.ID) != nil)
}

// domainCodeRefs: a domain document says what holds, in the domain's
// words; it points at no code (ref-in-domain). Code references belong to
// blueprints, which pin the commit they were written against.
func domainCodeRefs(doc *bp.Document) []bp.Problem {
	if !doc.IsDomain() {
		return nil
	}
	var out []bp.Problem
	for _, t := range doc.Traces() {
		for _, n := range t.Nodes {
			if n.Ref != "" {
				p := bp.NewProblem(rules.RefInDomain, n.Line, fmt.Sprintf("trace %d, step %s: ref %s points at code; a domain document says what holds, not where, so leave the ref to the blueprints that change it", t.Index+1, n.ID, n.Ref))
				p.Node = n.ID
				out = append(out, p)
			}
		}
	}
	return out
}

func pathList(c DomainContext) string {
	var s []string
	for _, p := range c.Paths {
		s = append(s, p.String())
	}
	return strings.Join(s, "; ")
}

// Moves is what domain-moved needs beyond Domains: where a domain whose live
// document is gone moved, as its tombstone says (spec 20.7).
type Moves interface {
	// Moved is the team a domain of team moved to and the version its
	// first release there has, its source's last plus one.
	Moved(team, domain string) (to string, next int64, ok bool)
}

// movedProblems: a pin to a domain that moved is domain-moved, with the new pin
// as its fix. The old versions keep resolving where they are kept.
func movedProblems(doc *bp.Document, ds Domains) []bp.Problem {
	mv, ok := ds.(Moves)
	if !ok {
		return nil
	}
	var pins []bp.DomainRef
	if doc.IsDomain() {
		if up, ok := doc.DomainParent(); ok {
			pins = append(pins, up)
		}
	} else {
		pins = doc.DomainRefsNamed()
	}
	var out []bp.Problem
	for _, r := range pins {
		to, next, ok := mv.Moved(r.Team, r.Domain)
		if !ok {
			continue
		}
		repin := bp.DomainRef{Team: to, Domain: r.Domain, Version: next}
		p := bp.NewProblem(rules.DomainMoved, doc.Frontmatter().KeyLine(bp.KeyParent), fmt.Sprintf("%s moved to %s; repin to %s", r.Domain, to, repin))
		p.Fix = doc.ParentFix(r.String(), repin.String())
		out = append(out, p)
	}
	return out
}

// Logs is what the adoption lines need beyond Domains: the live document
// of a domain, whose review log holds the proposals and decisions.
type Logs interface {
	DomainLog(team, domain string) *bp.Document
}

// adoptionProblems say, per item of the blueprint's for blocks, what the
// domain did with it (spec 6.21): adopted and released (adopted-released),
// adopted (adopted-unreleased), declined (proposal-declined), or proposed and
// open (proposal-open). They read the domain's review log as the file says;
// an item never proposed, or whose domain is not held, has no line.
func adoptionProblems(doc *bp.Document, c DomainContext, ds Domains) []bp.Problem {
	id := strings.ToLower(doc.KalkaID())
	if doc.IsDomain() || id == "" {
		return nil
	}
	var out []bp.Problem
	for _, f := range doc.ForNodes() {
		node, amb := c.LookupNode(f.Ref)
		if amb != nil {
			continue
		}
		team, name, _ := bp.ParseNode(f.Ref)
		switch {
		case node != nil:
			team, name = node.Team(), node.DomainName()
		case team == "":
			team = doc.Team()
		}
		states := proposalStates(doc, ds, team, name, node, c)
		for _, it := range doc.ProposalItems(f.Ref, node) {
			s, item := latestFor(states, id, it.Name, name)
			if s == nil {
				continue
			}
			line := itemLine(doc, it)
			add := func(rule, format string, a ...any) {
				p := bp.NewProblem(rule, line, fmt.Sprintf(format, a...))
				p.Node = it.Name
				out = append(out, p)
			}
			switch {
			case s.Decision == nil:
				add(rules.ProposalOpen, "%s: proposed to %s on %s; the owner has not decided yet", it.Name, name, s.At[:10])
			case !s.Decision.Item(item).Adopted:
				if r := s.Decision.Item(item).Reason; r != "" {
					add(rules.ProposalDeclined, "%s: declined by %s: %s", it.Name, s.DecidedBy, r)
				} else {
					add(rules.ProposalDeclined, "%s: declined by %s", it.Name, s.DecidedBy)
				}
			case s.Stamped == 0:
				add(rules.AdoptedUnreleased, "%s: adopted as %s, not released yet", it.Name, adoptedAs(name, s.Decision.Item(item).As))
			default:
				add(rules.AdoptedReleased, "%s: adopted as %s in v%d; reference it instead", it.Name, adoptedAs(name, s.Decision.Item(item).As), s.Stamped)
			}
		}
	}
	return out
}

// proposalStates are the proposals to the domain team/name, as its log says
// them; for one the plan founds, node nil, the requests for that.
func proposalStates(doc *bp.Document, ds Domains, team, name string, node *bp.Document, c DomainContext) []bp.ProposalState {
	logs, ok := ds.(Logs)
	if !ok || doc.KalkaID() == "" {
		return nil
	}
	var log *bp.Document
	if node != nil {
		log = logs.DomainLog(team, name)
	} else if parent := c.FoundingParent(team, name); parent != nil && team == doc.Team() {
		// The request lies in this blueprint's log when its own team is
		// asked, else in the parent's.
		log = doc
	} else if parent != nil && team == parent.Team() {
		log = logs.DomainLog(team, parent.DomainName())
	}
	if log == nil {
		return nil
	}
	// A log can carry requests to found other nodes too.
	var states []bp.ProposalState
	for _, s := range log.FileProposals() {
		founds := s.Proposal.Found != ""
		if founds && s.Proposal.Target == team+"/"+name || !founds && node != nil {
			states = append(states, s)
		}
	}
	return states
}

// latestFor is the latest proposal of the source holding the item, by its
// name or, once adopted, by the name it was adopted as; superseded ones
// do not count. It returns the name the proposal knows the item by.
func latestFor(states []bp.ProposalState, source, name, node string) (*bp.ProposalState, string) {
	var found *bp.ProposalState
	cur := name
	for i, s := range states {
		if s.Proposal.Direct || s.Proposal.SourceID != source || s.Superseded != "" {
			continue
		}
		for _, it := range s.Proposal.Items {
			if it.Name == cur || it.Name == name {
				found, cur = &states[i], it.Name
				if s.Decision != nil && s.Decision.Item(it.Name).Adopted && it.Kind == bp.ItemInvariant && it.Case == bp.CaseNew {
					// Proposed again later, it is a change of what it became.
					cur = s.Decision.Item(it.Name).As
				}
				break
			}
		}
	}
	if found != nil {
		for _, it := range found.Proposal.Items {
			if it.Name == cur || it.Name == name {
				return found, it.Name
			}
		}
	}
	return found, name
}

func adoptedAs(node string, as string) string { return node + "#" + as }

// itemLine is the line of a for block item in doc.
func itemLine(doc *bp.Document, it bp.ProposalItem) int {
	if it.Case == bp.CaseRetire {
		for _, r := range doc.Retires() {
			if r.Ref == it.Name {
				return r.Line
			}
		}
	}
	if it.Kind == bp.ItemTerm {
		for _, t := range doc.Glossary() {
			if t.Term == it.Name {
				return t.Line
			}
		}
	}
	for _, v := range doc.Invariants() {
		if v.ID == it.Name {
			return v.Line
		}
	}
	return 0
}
