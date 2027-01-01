package check

import (
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The domain tree (spec 6.12): a domain node pins its parent's version
// with kalka_parent, so one pin names a whole path from the root. A
// document is read against the paths of the domain nodes it names.

// DomainPath is the path from the root to one domain node, at the pinned
// versions: Nodes[0] is the root, the last the node itself. Missing names
// the first version on the way that is not available (Nodes then holds
// the part below it); Cycle is set when the pins lead back, by the pin
// Back of Nodes[0]. Refs are the
// nodes' pins, team, name and version, beside Nodes: a path may cross
// teams (a domain team's root, a product team's subdomain below it).
type DomainPath struct {
	Ref     bp.DomainRef
	Nodes   []*bp.Document
	Refs    []bp.DomainRef
	Missing *bp.DomainRef
	Cycle   bool
	Back    bp.DomainRef
}

// key names a node across teams.
func key(team, domain string) string { return team + "/" + domain }

// crossTeam reports a path whose nodes are of more than one team.
func (p DomainPath) crossTeam() bool {
	for _, r := range p.Refs {
		if r.Team != p.Ref.Team {
			return true
		}
	}
	return false
}

// Complete reports whether every version on the path is available.
func (p DomainPath) Complete() bool { return p.Missing == nil && !p.Cycle && len(p.Nodes) > 0 }

// Names are the domain names on the path, root first.
func (p DomainPath) Names() []string {
	var out []string
	for _, n := range p.Nodes {
		out = append(out, n.DomainName())
	}
	return out
}

// String shows the path with its versions, root first; with each node's
// team when the path crosses teams.
func (p DomainPath) String() string {
	var parts []string
	cross := p.crossTeam()
	for i, n := range p.Nodes {
		s := bp.AtVersion(n.DomainName(), n.DomainVersion())
		if cross {
			s = bp.NodeName(p.Refs[i].Team, s)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " › ")
}

// pathFrom follows the pins up from a domain node's document (the node at
// its version v).
func pathFrom(ref bp.DomainRef, node *bp.Document, ds Domains) DomainPath {
	p := DomainPath{Ref: ref}
	seen := map[string]bool{}
	cur, curRef := node, ref
	for cur != nil {
		if k := key(curRef.Team, curRef.Domain); seen[k] {
			p.Cycle, p.Back = true, curRef
			break
		} else {
			seen[k] = true
		}
		p.Nodes = append(p.Nodes, cur)
		p.Refs = append(p.Refs, curRef)
		up, ok := cur.DomainParent()
		if !ok {
			break
		}
		var next *bp.Document
		if ds != nil {
			next = ds.Version(up.Team, up.Domain, up.Version)
		}
		if next == nil {
			m := up
			p.Missing = &m
			break
		}
		cur, curRef = next, up
	}
	slices.Reverse(p.Nodes)
	slices.Reverse(p.Refs)
	return p
}

// ResolvePath is the path of the node a reference names, or a path with
// Missing set to the reference itself when the node is not available.
func ResolvePath(ref bp.DomainRef, ds Domains) DomainPath {
	var node *bp.Document
	if ds != nil {
		node = ds.Version(ref.Team, ref.Domain, ref.Version)
	}
	if node == nil {
		m := ref
		return DomainPath{Ref: ref, Missing: &m}
	}
	return pathFrom(ref, node, ds)
}

// ownPath is a domain document's own path: its ancestors at the versions
// its pin names, and itself.
func ownPath(doc *bp.Document, ds Domains) DomainPath {
	ref := bp.DomainRef{Team: doc.Team(), Domain: doc.DomainName(), Version: doc.DomainVersion()}
	return pathFrom(ref, doc, ds)
}

// DomainContext is what a document is read against: the paths of the
// domain nodes it names (for a domain document, its own path), and every
// node on them by team and name. A node two paths hold at different
// versions is read at the newer (ancestor-versions-differ says so).
type DomainContext struct {
	Paths []DomainPath
	// Plan are the plan nodes above a blueprint, root first: their own
	// words and invariants are on its knowledge path too.
	Plan []*bp.Document
	// top is the document whose kalka_parent names the domains: a top-level
	// blueprint itself, a story's root epic. Nil for a story when a plan
	// node above is not here, so its domains are not known.
	top   *bp.Document
	nodes map[string]*bp.Document
	names map[string][]string // domain name → the keys of the nodes so named
}

// Nodes is how many domain nodes the paths hold.
func (c DomainContext) Nodes() int { return len(c.nodes) }

// Lookup is the node a reference names: by team and name, or by name
// alone when one node on the paths has it. Two nodes of one name in
// different teams make a bare name ambiguous: Lookup returns nil and
// their keys, so the reference can be written with its team (domain-needs-team).
func (c DomainContext) Lookup(team, domain string) (*bp.Document, []string) {
	if team != "" {
		return c.nodes[key(team, domain)], nil
	}
	switch ks := c.names[domain]; len(ks) {
	case 0:
		return nil, nil
	case 1:
		return c.nodes[ks[0]], nil
	default:
		return nil, ks
	}
}

// keyOf is the key of the node Lookup finds, or "".
func (c DomainContext) keyOf(team, domain string) string {
	if team != "" {
		return key(team, domain)
	}
	if ks := c.names[domain]; len(ks) == 1 {
		return ks[0]
	}
	return ""
}

// ambiguous is domain-needs-team's message: the reference written with each team.
func ambiguous(what string, keys []string, id string) string {
	var with []string
	for _, k := range keys {
		if id != "" {
			k += "#" + id
		}
		with = append(with, k)
	}
	return fmt.Sprintf("%s: nodes of several teams on the domain paths are named so; write it with its team: %s", what, strings.Join(with, " or "))
}

// LookupNode is Lookup of a node as for and references write it.
func (c DomainContext) LookupNode(s string) (*bp.Document, []string) {
	team, domain, ok := bp.ParseNode(s)
	if !ok {
		return nil, nil
	}
	return c.Lookup(team, domain)
}

// FoundingParent is the node on the path that a new child, named by a for
// block, goes under: one segment above it, in the child's team if that has
// one, else in any. Nil when there is none, or several.
func (c DomainContext) FoundingParent(team, child string) *bp.Document {
	i := strings.LastIndex(child, ".")
	if i <= 0 {
		return nil
	}
	if up, _ := c.Lookup(team, child[:i]); up != nil {
		return up
	}
	up, _ := c.Lookup("", child[:i])
	return up
}

func domainContext(doc *bp.Document, ds Domains, docs Docs) DomainContext {
	c := DomainContext{nodes: map[string]*bp.Document{}, names: map[string][]string{}}
	if doc.IsDomain() {
		if doc.DomainName() != "" {
			c.Paths = []DomainPath{ownPath(doc, ds)}
		}
	} else {
		if c.top = topOf(doc, docs); c.top != nil {
			for _, r := range c.top.DomainRefsNamed() {
				c.Paths = append(c.Paths, ResolvePath(r, ds))
			}
		}
		c.Plan, _, _ = PlanPath(doc, docs)
	}
	for _, p := range c.Paths {
		for i, n := range p.Nodes {
			k := key(p.Refs[i].Team, n.DomainName())
			old, ok := c.nodes[k]
			if !ok {
				c.names[n.DomainName()] = append(c.names[n.DomainName()], k)
				slices.Sort(c.names[n.DomainName()])
			}
			if !ok || n.DomainVersion() > old.DomainVersion() {
				c.nodes[k] = n
			}
		}
	}
	return c
}

// topOf is the document whose domain pins a blueprint rests on (spec
// 6.18): itself at the top level; for a story its root epic, as released,
// followed up the plan tree. Nil when an epic above is not here or the
// parents lead back (parent-not-found, plans-not-here or parent-cycle says so).
func topOf(doc *bp.Document, docs Docs) *bp.Document {
	path, missing, cycle := PlanPath(doc, docs)
	switch {
	case missing != "" || cycle:
		return nil
	case len(path) == 0:
		return doc
	}
	return path[0]
}

// Complete reports whether every path is complete.
func (c DomainContext) Complete() bool {
	for _, p := range c.Paths {
		if !p.Complete() {
			return false
		}
	}
	return true
}

// label is a node's name as a reference writes it: with its team where
// nodes of two teams on the paths have the name (domain-needs-team).
func (c DomainContext) label(team, name string) string {
	if len(c.names[name]) > 1 {
		return key(team, name)
	}
	return name
}

// changedAbove is a domain invariant as the nearest plan node above changes
// it, and that plan node; nil when none does.
func (c DomainContext) changedAbove(r bp.InvRef) (*bp.Invariant, *bp.Document) {
	for _, a := range slices.Backward(c.Plan) {
		if v := a.ItemFor(r); v != nil && ItemKind(*v, c) == bp.ItemChanged {
			return v, a
		}
	}
	return nil, nil
}

// itemAbove is the nearest plan node above with an invariant of this name in
// a block for the domain, nil when none has one.
func (c DomainContext) itemAbove(r bp.InvRef) *bp.Document {
	for _, a := range slices.Backward(c.Plan) {
		if a.ItemFor(r) != nil {
			return a
		}
	}
	return nil
}

// termAbove is a domain's term as the nearest plan node above changes it, and
// that plan node; nil when none does.
func (c DomainContext) termAbove(node, term string) (*bp.Term, *bp.Document) {
	n, _ := c.LookupNode(node)
	if nodeTerm(n, term) == nil {
		return nil, nil
	}
	for _, a := range slices.Backward(c.Plan) {
		for _, t := range a.Glossary() {
			if t.For == "" || bp.PhraseKey(t.Term) != bp.PhraseKey(term) {
				continue
			}
			if at, _ := c.LookupNode(t.For); at == n {
				return &t, a
			}
		}
	}
	return nil, nil
}

// namesOf are the names a node's invariant has beside its id, for one the
// plan changes in a block for the node: with the node's team, and without
// it where that says one node.
func (c DomainContext) namesOf(v bp.Invariant) []string {
	team, name, _ := bp.ParseNode(v.For)
	k := c.keyOf(team, name)
	if k == "" {
		return nil
	}
	out := []string{k + "#" + v.ID}
	if len(c.names[name]) == 1 {
		out = append(out, name+"#"+v.ID)
	}
	return out
}

// upTo are the labels of the nodes from the root to a node, on the first
// path that has it: those whose words a text of the node is written in.
func (c DomainContext) upTo(k string) []string {
	for _, p := range c.Paths {
		var out []string
		for i, n := range p.Nodes {
			out = append(out, c.label(p.Refs[i].Team, n.DomainName()))
			if key(p.Refs[i].Team, n.DomainName()) == k {
				return out
			}
		}
	}
	return nil
}

// readAt is the node a path holds at i, at the version it is read at: the
// newest any path has (ancestor-versions-differ). superseded reports that the
// path's own is older, so that its words are the newer version's to give.
func (c DomainContext) readAt(p DomainPath, i int) (n *bp.Document, superseded bool) {
	n = c.nodes[key(p.Refs[i].Team, p.Nodes[i].DomainName())]
	return n, n != p.Nodes[i] && n.DomainVersion() > p.Nodes[i].DomainVersion()
}

// Node is the pinned node of the first path, the document domain-newer and
// invariant-gone-in-newer compare with newer versions.
func (c DomainContext) node(i int) *bp.Document {
	if i >= len(c.Paths) || len(c.Paths[i].Nodes) == 0 || c.Paths[i].Missing != nil && len(c.Paths[i].Nodes) == 0 {
		return nil
	}
	p := c.Paths[i]
	last := p.Nodes[len(p.Nodes)-1]
	if last.DomainName() != p.Ref.Domain {
		return nil
	}
	return last
}

// termsOf are a path's terms, root first, each with the node that defines
// it; a term an ancestor already defines (term-redefined) keeps the ancestor's. The
// words of a node another path holds at a newer version come with that
// path.
func (c DomainContext) termsOf(p DomainPath) []bp.Term {
	var out []bp.Term
	seen := map[string]bool{}
	for i := range p.Nodes {
		n, superseded := c.readAt(p, i)
		if superseded {
			continue
		}
		for _, t := range n.Glossary() {
			if seen[bp.PhraseKey(t.Term)] {
				continue
			}
			seen[bp.PhraseKey(t.Term)] = true
			t.Domain = c.label(p.Refs[i].Team, n.DomainName())
			t.Rules = nil
			out = append(out, t)
		}
	}
	return out
}

// addRules fills the terms' rules: the invariants doc is read against that
// mention them, the domain nodes' first, root first, then those of the plan
// nodes above, then its own. One the plan retires is none.
func addRules(terms []bp.Term, doc *bp.Document, c DomainContext) {
	m := bp.NewMatcher(terms)
	var domain, above, own []pathInvariant
	for _, v := range pathInvariants(doc, c, c.Plan) {
		switch {
		case v.item != "":
			domain = append(domain, v)
		case strings.HasPrefix(v.ref, bp.ParentRef+"#"):
			above = append(above, v)
		default:
			own = append(own, v)
		}
	}
	at := map[string]int{}
	for _, p := range c.Paths {
		for i, n := range p.Nodes {
			k := key(p.Refs[i].Team, n.DomainName())
			for _, v := range c.nodes[k].Invariants() {
				if _, ok := at[k+"#"+v.ID]; !ok {
					at[k+"#"+v.ID] = len(at)
				}
			}
		}
	}
	slices.SortStableFunc(domain, func(a, b pathInvariant) int { return at[a.item] - at[b.item] })
	for _, v := range slices.Concat(domain, above, own) {
		r := bp.TermRule{Ref: v.ref, Statement: v.statement}
		if v.item != "" {
			node, id, _ := strings.Cut(v.item, "#")
			team, name, _ := strings.Cut(node, "/")
			r.Changed, r.Ref = v.changed, c.label(team, name)+"#"+id
		}
		for j := range mentioned(m, v.statement, v.words) {
			terms[j].Rules = append(terms[j].Rules, r)
		}
	}
}

// cycleOf is parent-cycle's message: which pin leads back, and where to mend it. A
// document outside the circle can only wait for the domain's owner.
func cycleOf(doc *bp.Document, p DomainPath) string {
	at := p.Refs[0] // the node whose pin leads back
	inside, back := false, key(p.Back.Team, p.Back.Domain)
	for i := range p.Refs {
		k := key(p.Refs[i].Team, p.Refs[i].Domain)
		inside = inside || doc.IsDomain() && k == key(doc.Team(), doc.DomainName())
		if k == back {
			break // the nodes below only lead to the circle
		}
	}
	if back == key(at.Team, at.Domain) {
		if p.Back.Unversioned() {
			return fmt.Sprintf("%s names itself as its parent; remove kalka_parent from its document", at.Domain)
		}
		if inside {
			return fmt.Sprintf("%s names its own version %d as its parent; versions already follow each other, so remove kalka_parent", at.Domain, p.Back.Version)
		}
		return fmt.Sprintf("%s names its own version %d as its parent, which leads nowhere; the mistake is in the domain document of %s, where its owner removes kalka_parent", at, p.Back.Version, at.Domain)
	}
	msg := fmt.Sprintf("the domain pins lead back to %s: %s; a domain tree has one root", p.Back.Domain, p.String())
	if !inside {
		msg += "; the mistake is in those domain documents, not in this one"
	}
	return msg
}

// treeProblems are the domain-tree rules (D…) of a document.
func treeProblems(doc *bp.Document, c DomainContext, ds Domains) []bp.Problem {
	var out []bp.Problem
	fm := doc.Frontmatter()
	// A domain node's path starts at its parent pin; a blueprint's at the
	// domains its kalka_parent names, or its epic's.
	pin := fm.KeyLine(bp.KeyParent)
	for _, p := range c.Paths {
		switch {
		case p.Cycle:
			out = append(out, bp.NewProblem(rules.ParentCycle, pin, cycleOf(doc, p)))
		case p.Missing != nil && len(p.Nodes) > 0:
			out = append(out, bp.NewProblem(rules.DomainNotHere, pin, fmt.Sprintf("%s, on the path of %s to the root, is not kept here, so the rules that need it were not run", p.Missing, p.Ref)))
		}
	}
	if doc.IsDomain() {
		if len(c.Paths) == 1 {
			out = append(out, nodeProblems(doc, c.Paths[0], ds)...)
		}
		return out
	}
	out = append(out, diamond(doc, c)...)
	return out
}

// nodeProblems are the rules of one domain node against its ancestors and
// siblings: term-redefined, term-repeated, parent-domain-newer,
// term-shared-by-siblings, unknown-term.
func nodeProblems(doc *bp.Document, p DomainPath, ds Domains) []bp.Problem {
	var out []bp.Problem
	name := doc.DomainName()
	var anc []*bp.Document
	if len(p.Nodes) > 1 && p.Nodes[len(p.Nodes)-1] == doc {
		anc = p.Nodes[:len(p.Nodes)-1]
	}
	// Words the ancestors define, with the node that defines each.
	above := map[string]defined{}
	var ancTerms []bp.Term
	for _, a := range anc {
		for _, t := range a.Glossary() {
			for _, ph := range append(append([]string{t.Term}, t.Forms...), t.Aliases...) {
				if _, ok := above[bp.PhraseKey(ph)]; !ok {
					above[bp.PhraseKey(ph)] = defined{a.DomainName() + "#" + t.Term, t}
				}
			}
			tt := t
			tt.Domain = a.DomainName()
			ancTerms = append(ancTerms, tt)
		}
	}
	for _, t := range doc.Glossary() {
		for _, ph := range append(append([]string{t.Term}, t.Forms...), t.Aliases...) {
			if w, ok := above[bp.PhraseKey(ph)]; ok {
				var pr bp.Problem
				switch {
				case repeats(t, w.term):
					pr = bp.NewProblem(rules.TermRepeated, t.Line, fmt.Sprintf("glossary, %s: %s defines it the same way; the entry here adds nothing and can go", t.Term, w.where))
				case adding(t, w.term) != "":
					pr = bp.NewProblem(rules.TermRedefined, t.Line, fmt.Sprintf("glossary, %s: %s defines it the same way, and %s here has no effect; it belongs in the entry there: drop this one and ask the owner of that domain to add it", t.Term, w.where, adding(t, w.term)))
				default:
					pr = bp.NewProblem(rules.TermRedefined, t.Line, fmt.Sprintf("glossary, %s: %q is already defined above, as %s; a subdomain only adds words: drop it here, use another word, or narrow the inherited one with an invariant that mentions it", t.Term, ph, w.where))
				}
				pr.Node = t.Term
				out = append(out, pr)
				break
			}
		}
	}
	// Terms on the path, for see.
	pathKeys := map[string]bool{}
	for _, t := range append(slices.Clone(ancTerms), doc.Glossary()...) {
		pathKeys[bp.PhraseKey(t.Term)] = true
		for _, f := range t.Forms {
			pathKeys[bp.PhraseKey(f)] = true
		}
	}
	if _, sub := doc.DomainParent(); sub && p.Complete() {
		for _, t := range doc.Glossary() {
			for _, s := range t.See {
				if !pathKeys[bp.PhraseKey(s)] {
					pr := bp.NewProblem(rules.UnknownTerm, t.Line, fmt.Sprintf("glossary, %s: see names %q, which is not a term of this glossary or of a domain above it", t.Term, s))
					pr.Node = t.Term
					out = append(out, pr)
				}
			}
		}
	}
	// The parent is newer than the pin (parent-domain-newer).
	if up, ok := doc.DomainParent(); ok && ds != nil && !(up.Domain == name && up.Team == doc.Team()) {
		if l := ds.Latest(up.Team, up.Domain); !up.Unversioned() && l > up.Version {
			out = append(out, bp.NewProblem(rules.ParentDomainNewer, doc.Frontmatter().KeyLine(bp.KeyParent), fmt.Sprintf("v%d of %s is available; this node's parent is v%d, and moves when its owner chooses", l, up.Domain, up.Version)))
		}
		// Siblings that define a term the same way (term-shared-by-siblings).
		if sib, ok := ds.(Siblings); ok {
			for _, s := range sib.Children(up.Team, up.Domain) {
				if s.DomainName() == name && s.Team() == doc.Team() {
					continue
				}
				for _, t := range doc.Glossary() {
					for _, o := range s.Glossary() {
						if bp.PhraseKey(t.Term) == bp.PhraseKey(o.Term) && bp.PhraseKey(t.Definition) == bp.PhraseKey(o.Definition) {
							pr := bp.NewProblem(rules.TermSharedBySiblings, t.Line, fmt.Sprintf("glossary, %s: %s defines it the same way; lift it to %s, their common parent", t.Term, s.DomainName(), up.Domain))
							pr.Node = t.Term
							out = append(out, pr)
						}
					}
				}
			}
		}
	}
	return out
}

// Siblings is what term-shared-by-siblings needs beyond Domains: the live
// documents of the domain nodes whose parent is the given domain.
type Siblings interface {
	Children(team, domain string) []*bp.Document
}

// diamond reports named domain nodes that pin different versions of a
// common ancestor (ancestor-versions-differ).
func diamond(doc *bp.Document, c DomainContext) []bp.Problem {
	var out []bp.Problem
	line := doc.Frontmatter().KeyLine(bp.KeyParent)
	for i := 0; i < len(c.Paths); i++ {
		for j := i + 1; j < len(c.Paths); j++ {
			a, b := c.Paths[i], c.Paths[j]
			for xi, x := range a.Nodes {
				for yi, y := range b.Nodes {
					if a.Refs[xi].Team == b.Refs[yi].Team && x.DomainName() == y.DomainName() && x.DomainVersion() != y.DomainVersion() {
						hi := max(x.DomainVersion(), y.DomainVersion())
						out = append(out, bp.NewProblem(rules.AncestorVersionsDiffer, line, fmt.Sprintf("inconsistent ancestor versions of %s: %s, and %s; it is read at v%d", x.DomainName(), a.String(), b.String(), hi)))
					}
				}
			}
		}
	}
	return out
}

// qualifyProblems: when the named domain nodes define one word in two
// ways, an unqualified use is word-ambiguous.
func qualifyProblems(doc *bp.Document, c DomainContext, g Glossary) []bp.Problem {
	if doc.IsDomain() || len(c.Paths) < 2 || g.State != GlossaryHeld {
		return nil
	}
	// meanings are a word's definitions among the terms a qualifier leaves,
	// each with the node that gives it.
	meanings := func(word, qualifier string) map[string]string {
		k, out := bp.PhraseKey(word), map[string]string{}
		for _, t := range g.Terms {
			if qualifier != "" && !t.From(qualifier) {
				continue
			}
			for _, ph := range append([]string{t.Term}, t.Forms...) {
				if bp.PhraseKey(ph) == k {
					out[bp.PhraseKey(t.Definition)] = t.Domain
				}
			}
		}
		return out
	}
	m := bp.NewMatcher(g.Terms)
	var out []bp.Problem
	for _, u := range doc.TermUses(m) {
		ds := meanings(u.Surface, u.Qualifier)
		if _, name, ok := strings.Cut(u.Qualifier, "/"); ok && len(ds) == 0 {
			// A team that has no such node leaves the bare name.
			ds = meanings(u.Surface, name)
		}
		if len(ds) < 2 {
			continue
		}
		var names []string
		for _, d := range ds {
			names = append(names, d+"#"+u.Surface)
		}
		slices.Sort(names)
		p := bp.NewProblem(rules.WordAmbiguous, u.Line, fmt.Sprintf("%q means different things in the named domains; write %s", u.Surface, strings.Join(names, " or ")))
		p.Node = u.Node
		if u.Column > 0 {
			p.Column, p.EndLine, p.EndColumn = u.Column, u.EndLine, u.EndColumn
		}
		out = append(out, p)
	}
	return out
}
