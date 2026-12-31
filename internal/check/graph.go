package check

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The graph canvas (spec 6.18, 11.1): the lens drawn instead of printed.
// Graph is what the canvas draws and kalka graph --json prints: the
// documents of the lens as cards, their goals, invariants, terms
// and trace steps as items, the edges between them, and the states and
// open items the rules already compute. Nothing here is new information;
// nothing about layout is in it.

// Kinds of graph nodes.
const (
	GraphDomain    = "domain"    // a domain node
	GraphPlan      = "plan"      // a plan node, leaf or not
	GraphGoal      = "goal"      // items of a card …
	GraphInvariant = "invariant" //
	GraphTerm      = "term"      //
	GraphStep      = "step"      // … and a trace step
)

// Kinds of graph edges.
const (
	EdgeParent       = "parent"        // plan tree: parent → child
	EdgeDomainParent = "domain-parent" // domain tree: parent → subdomain, Label the pinned version
	EdgePin          = "pin"           // kalka_domain: plan node → domain node
	EdgeRealizes     = "realizes"      // goal or first-lane step → the goal it realizes
	EdgeStep         = "step-realizes" // trace step → the step a lane above it realizes
	EdgeGuards       = "guards"        // trace step → invariant
)

// Markers on nodes and edges.
const (
	MarkUnguarded    = "unguarded"    // an invariant no step guards
	MarkParentNewer  = "parent-newer" // parent-domain-newer, on a domain-tree edge
	MarkInconsistent = "inconsistent" // ancestor-versions-differ: two versions of one ancestor
	MarkCycle        = "cycle"        // kalka_parent leads back
	MarkBlockErrors  = "block-errors" // a typed block that was not read
	MarkAmbiguous    = "ambiguous"    // two documents claim one domain version
	MarkDivergence   = "divergence:"  // prefix: a trace divergence, by class
	MarkNotHere      = "not-here"     // a placeholder
	MarkArchived     = "archived"     //
	MarkImplemented  = "implemented"  //
	MarkGoalPrefix   = "state:"       // prefix: a goal state
	MarkDeviation    = "deviation"    // a deviation entry on the item
	MarkUnseenPrefix = "new:"         // prefix: entries not seen yet (app only)
)

// Graph is the lens around one document as nodes and edges.
type Graph struct {
	// Focus is the id of the focus's card.
	Focus string      `json:"focus"`
	Title string      `json:"title"`
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
	// Open are the places that need a person, in the documents held here,
	// grouped by card in lens order.
	Open []OpenItem `json:"open"`
	// Alone is set when the focus has no parent, no domain, no goals and
	// no children: it is not part of a graph.
	Alone bool `json:"alone,omitempty"`
}

// GraphNode is a card (a document) or an item of one.
type GraphNode struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Card is the card an item belongs to; empty for a card.
	Card string `json:"card,omitempty"`
	// Band is "domain" or "plan" for a card.
	Band string `json:"band,omitempty"`
	// A card: its document. Rel is where it is held, when known.
	KalkaID string `json:"kalka_id,omitempty"`
	Rel     string `json:"rel,omitempty"`
	// Kept: the card is a kept domain version, not the live document at
	// Rel (open it with its version). Scope is where it is held: personal
	// or a team's name.
	Kept    bool   `json:"kept,omitempty"`
	Scope   string `json:"scope,omitempty"`
	Title   string `json:"title,omitempty"`
	Issue   string `json:"issue,omitempty"`
	Owner   string `json:"owner,omitempty"`
	Domain  string `json:"domain,omitempty"`
	Version int64  `json:"version,omitempty"`
	// Approval is a team document's approval state (spec 6.18): computed
	// from its review log, as the file says or, in the app, from the
	// entries that count.
	Approval *bp.Approval `json:"approval,omitempty"`
	// Focus marks the focus's card; Child a child of it; Placeholder a
	// document this copy does not hold.
	Focus       bool `json:"focus,omitempty"`
	Child       bool `json:"child,omitempty"`
	Placeholder bool `json:"placeholder,omitempty"`
	// Errors and Warnings count the document's diagnostics.
	Errors   int `json:"errors,omitempty"`
	Warnings int `json:"warnings,omitempty"`
	// Prose, General and Orphaned count review threads not on an item: in
	// prose sections, on the whole document, on removed sections.
	Prose    int `json:"prose,omitempty"`
	General  int `json:"general,omitempty"`
	Orphaned int `json:"orphaned,omitempty"`
	// An item: its id in the document, its text, and its state.
	Item  string `json:"item,omitempty"`
	Text  string `json:"text,omitempty"`
	State string `json:"state,omitempty"`
	// Anchor is the comment anchor, <slug>#<id>; Threads the threads on it.
	Anchor  string `json:"anchor,omitempty"`
	Threads int    `json:"threads,omitempty"`
	// A step: its trace (1-based), lane, and code reference.
	Trace int    `json:"trace,omitempty"`
	Lane  string `json:"lane,omitempty"`
	Ref   string `json:"ref,omitempty"`
	// Lanes are the step's trace lanes, and Divergences those on the step,
	// so the canvas says them in the Trace view's words.
	Lanes       []string        `json:"lanes,omitempty"`
	Divergences []bp.Divergence `json:"divergences,omitempty"`
	// GuardedBy are, for an invariant, the guarding steps of plans the graph
	// does not draw; those it draws are edges.
	GuardedBy []Guard `json:"guarded_by,omitempty"`
	// GuardedWhenBuiltBy are those of implemented plans.
	GuardedWhenBuiltBy []Guard `json:"guarded_when_built_by,omitempty"`
	// Markers say what needs attention, and the quiet facts of a card.
	Markers []string `json:"markers,omitempty"`
	// Open counts the open items inside a card.
	Open int `json:"open,omitempty"`
	// New counts entries not seen yet (the app's read marks; never in
	// kalka graph).
	New int `json:"new,omitempty"`
}

// GraphEdge links two nodes.
type GraphEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Label  string `json:"label,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
	Marker string `json:"marker,omitempty"`
}

// OpenItem is a place that needs a person.
type OpenItem struct {
	Node string `json:"node"`
	Card string `json:"card"`
	// Kind is unclaimed, unguarded or the class of
	// a trace divergence.
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// GraphOptions are Options and what only the app knows.
type GraphOptions struct {
	Options
	// Where says where a document is held, for links; nil leaves it empty.
	Where func(*bp.Document) Where
	// Divergences adds the reader-dependent divergences (unresolved and
	// stale references) of a document's trace blocks, by trace index. They
	// are markers on the steps, not open items.
	Divergences func(*bp.Document) map[int][]bp.Divergence
	// Unseen are the entry ids of a document not seen yet.
	Unseen func(*bp.Document) map[string]bool
}

// Where is where a card's document is held: its path relative to the
// folder, whether the card is a kept domain version rather than the live
// document there, and its scope.
type Where struct {
	Rel   string
	Kept  bool
	Scope string
}

// versionLabel is a pin's version on its edge, nothing for one without.
func versionLabel(v int64) string {
	if v == 0 {
		return ""
	}
	return fmt.Sprintf("v%d", v)
}

func domainKey(name string, v int64) string { return fmt.Sprintf("domain:%s@v%d", name, v) }

func planKey(d *bp.Document, file string) string {
	if id := d.KalkaID(); id != "" {
		return "plan:" + id
	}
	return "plan:file:" + filepath.ToSlash(file)
}

// graphBuilder holds the graph while it is put together.
type graphBuilder struct {
	g     *Graph
	o     GraphOptions
	lens  Lens
	index map[string]int // node id → index in g.Nodes
	cards map[*bp.Document]string
	// up is each plan card's ancestors, nearest first.
	up map[*bp.Document][]*bp.Document
	// divs are each card's trace divergences, by trace index.
	divs map[*bp.Document][][]bp.Divergence
	// domains by name, the first version in the lens.
	domains map[string]*bp.Document
}

// BuildGraph is the graph of the lens around doc; file names it.
func BuildGraph(file string, doc *bp.Document, o GraphOptions) Graph {
	lens := LensOf(doc, o.Options)
	b := &graphBuilder{g: &Graph{Title: doc.Title(), Nodes: []GraphNode{}, Edges: []GraphEdge{}, Open: []OpenItem{}},
		o: o, lens: lens, index: map[string]int{}, cards: map[*bp.Document]string{}, up: map[*bp.Document][]*bp.Document{}, domains: map[string]*bp.Document{},
		divs: map[*bp.Document][][]bp.Divergence{}}
	b.cardsOf(file)
	var docs []*bp.Document // every card with a document, in lens order
	for _, n := range b.g.Nodes {
		for d, id := range b.cards {
			if id == n.ID {
				docs = append(docs, d)
			}
		}
	}
	for _, d := range docs {
		b.items(d)
	}
	for _, d := range docs {
		b.links(d)
	}
	b.elsewhere(docs)
	b.openItems(docs)
	b.g.Alone = !doc.IsDomain() && doc.PlanParent() == "" && len(doc.DomainRefsNamed()) == 0 && len(doc.Goals()) == 0 && len(lens.Children) == 0
	return *b.g
}

func (b *graphBuilder) add(n GraphNode) int {
	if i, ok := b.index[n.ID]; ok {
		return i
	}
	b.index[n.ID] = len(b.g.Nodes)
	b.g.Nodes = append(b.g.Nodes, n)
	return len(b.g.Nodes) - 1
}

func (b *graphBuilder) node(id string) *GraphNode {
	if i, ok := b.index[id]; ok {
		return &b.g.Nodes[i]
	}
	return nil
}

func (b *graphBuilder) edge(e GraphEdge) {
	if b.node(e.From) == nil || b.node(e.To) == nil {
		return
	}
	for _, x := range b.g.Edges {
		if x.From == e.From && x.To == e.To && x.Kind == e.Kind {
			return
		}
	}
	b.g.Edges = append(b.g.Edges, e)
}

// card adds a document's card.
func (b *graphBuilder) card(d *bp.Document, id, band string) {
	if prev := b.node(id); prev != nil {
		// Two documents claim one domain version: one card, marked. The
		// same document found again (by another path) is no second claim.
		if !prev.Placeholder && !strings.EqualFold(prev.KalkaID, d.KalkaID()) && !hasMarker(prev.Markers, MarkAmbiguous) {
			prev.Markers = append(prev.Markers, MarkAmbiguous)
		}
		return
	}
	n := GraphNode{ID: id, Kind: GraphPlan, Band: band, KalkaID: d.KalkaID(), Title: d.Title(), Owner: d.Owner()}
	if band == "domain" {
		n.Kind, n.Domain, n.Version = GraphDomain, d.DomainName(), d.DomainVersion()
	}
	if r, ok := d.Issue(); ok {
		n.Issue = r.String()
	}
	if b.o.Where != nil {
		w := b.o.Where(d)
		n.Rel, n.Kept, n.Scope = w.Rel, w.Kept, w.Scope
	}
	if _, ok := d.Archived(); ok {
		n.Markers = append(n.Markers, MarkArchived)
	}
	if _, ok := d.Implemented(); ok {
		n.Markers = append(n.Markers, MarkImplemented)
	}
	if band != "domain" {
		n.Approval = b.o.approval(d)
	}
	res := Document(d, b.o.Options)
	b.divs[d] = res.Divergences
	for _, p := range res.Problems {
		switch p.Severity {
		case bp.Blocking, bp.Error:
			n.Errors++
		case bp.Warning:
			n.Warnings++
		}
		if marksBlock(p) && !hasMarker(n.Markers, MarkBlockErrors) {
			n.Markers = append(n.Markers, MarkBlockErrors)
		}
	}
	for _, t := range d.Traces() {
		if !t.Valid() && !hasMarker(n.Markers, MarkBlockErrors) {
			n.Markers = append(n.Markers, MarkBlockErrors)
		}
	}
	b.add(n)
	b.cards[d] = id
}

// marksBlock reports whether a diagnostic marks the document's card: a block
// is not written as the language wants. A trace with an error of another
// kind is marked for being invalid.
func marksBlock(p bp.Problem) bool {
	return p.Is(rules.Lexical) && p.Severity == bp.Error
}

func hasMarker(ms []string, m string) bool {
	for _, x := range ms {
		if x == m {
			return true
		}
	}
	return false
}

// cardsOf adds the cards of the lens and the tree edges between them:
// the domain band first, root at the top, then the plan tree.
func (b *graphBuilder) cardsOf(file string) {
	l, doc := b.lens, b.lens.Focus
	// Domain band.
	for _, p := range l.Domains.Paths {
		if p.Missing != nil {
			id := domainKey(p.Missing.Domain, p.Missing.Version)
			b.add(GraphNode{ID: id, Kind: GraphDomain, Band: "domain", Domain: p.Missing.Domain, Version: p.Missing.Version, Title: p.Missing.Domain, Placeholder: true, Markers: []string{MarkNotHere}})
		}
		for _, n := range p.Nodes {
			b.card(n, domainKey(n.DomainName(), n.DomainVersion()), "domain")
			if _, ok := b.domains[n.DomainName()]; !ok {
				b.domains[n.DomainName()] = n
			}
		}
	}
	focusID := planKey(doc, file)
	if doc.IsDomain() {
		focusID = domainKey(doc.DomainName(), doc.DomainVersion())
		b.card(doc, focusID, "domain")
	}
	// Domain-tree edges, with the pinned version and "newer parent".
	for _, p := range l.Domains.Paths {
		for i, n := range p.Nodes {
			up, ok := n.DomainParent()
			if !ok {
				continue
			}
			e := GraphEdge{From: domainKey(up.Domain, up.Version), To: domainKey(n.DomainName(), n.DomainVersion()), Kind: EdgeDomainParent, Label: versionLabel(up.Version)}
			if i == 0 {
				e.Dashed = true // the parent is the placeholder above
			}
			if b.o.Domains != nil {
				if latest := b.o.Domains.Latest(n.Team(), up.Domain); !up.Unversioned() && latest > up.Version {
					e.Marker = MarkParentNewer
					e.Label = fmt.Sprintf("v%d, v%d available", up.Version, latest)
				}
			}
			b.edge(e)
		}
	}
	// Inconsistent ancestor versions (ancestor-versions-differ): both paths marked.
	for i := 0; i < len(l.Domains.Paths); i++ {
		for j := i + 1; j < len(l.Domains.Paths); j++ {
			for _, x := range l.Domains.Paths[i].Nodes {
				for _, y := range l.Domains.Paths[j].Nodes {
					if x.DomainName() == y.DomainName() && x.DomainVersion() != y.DomainVersion() {
						for _, p := range []DomainPath{l.Domains.Paths[i], l.Domains.Paths[j]} {
							for _, n := range p.Nodes {
								if c := b.node(domainKey(n.DomainName(), n.DomainVersion())); c != nil && !hasMarker(c.Markers, MarkInconsistent) {
									c.Markers = append(c.Markers, MarkInconsistent)
								}
							}
						}
					}
				}
			}
		}
	}
	// Plan band: a missing node above, the path, the focus, the children.
	prev := ""
	if l.Missing != "" {
		prev = "plan:" + strings.ToLower(l.Missing)
		b.add(GraphNode{ID: prev, Kind: GraphPlan, Band: "plan", KalkaID: strings.ToLower(l.Missing), Title: l.Missing, Placeholder: true, Markers: []string{MarkNotHere}})
	}
	var chain []*bp.Document
	for _, p := range l.Plan {
		id := planKey(p, "")
		b.card(p, id, "plan")
		if prev != "" {
			b.edge(GraphEdge{From: prev, To: id, Kind: EdgeParent, Dashed: b.node(prev).Placeholder})
		}
		b.up[p] = reversed(chain)
		chain = append(chain, p)
		prev = id
	}
	if !doc.IsDomain() {
		b.card(doc, focusID, "plan")
		b.up[doc] = reversed(chain)
		if prev != "" {
			b.edge(GraphEdge{From: prev, To: focusID, Kind: EdgeParent, Dashed: b.node(prev).Placeholder})
		}
		if l.Cycle && len(l.Plan) > 0 {
			// Cut at the first repeated node: the edge back, marked.
			top := l.Plan[0]
			for d, id := range b.cards {
				if strings.EqualFold(d.KalkaID(), top.PlanParent()) {
					b.g.Edges = append(b.g.Edges, GraphEdge{From: id, To: b.cards[top], Kind: EdgeParent, Marker: MarkCycle})
					break
				}
			}
		}
	}
	b.node(focusID).Focus = true
	b.g.Focus = focusID
	for _, c := range l.Children {
		var id string
		if doc.IsDomain() {
			id = domainKey(c.DomainName(), c.DomainVersion())
			b.card(c, id, "domain")
			e := GraphEdge{From: focusID, To: id, Kind: EdgeDomainParent}
			if up, ok := c.DomainParent(); ok {
				e.Label = versionLabel(up.Version)
			}
			b.edge(e)
		} else {
			id = "plan:" + docKey(c, b.o.Docs)
			b.card(c, id, "plan")
			b.up[c] = append([]*bp.Document{doc}, reversed(chain)...)
			b.edge(GraphEdge{From: focusID, To: id, Kind: EdgeParent})
		}
		if n := b.node(id); n != nil {
			n.Child = true
		}
	}
	// kalka_domain pins of the plan cards, to domain cards in the lens.
	for _, n := range b.g.Nodes {
		if n.Band != "plan" || n.Placeholder {
			continue
		}
		for d, id := range b.cards {
			if id != n.ID {
				continue
			}
			for _, r := range d.DomainRefsNamed() {
				b.edge(GraphEdge{From: id, To: domainKey(r.Domain, r.Version), Kind: EdgePin, Label: versionLabel(r.Version)})
			}
		}
	}
}

func reversed(ds []*bp.Document) []*bp.Document {
	out := make([]*bp.Document, 0, len(ds))
	for i := len(ds) - 1; i >= 0; i-- {
		out = append(out, ds[i])
	}
	return out
}

// review counts a document's threads: root comments and deviations, by
// anchor.
type review struct {
	threads    map[string]int
	deviations map[string]bool
	unseen     map[string]int
	prose      int
	general    int
	orphaned   int
	unseenAll  int
}

func (b *graphBuilder) reviewOf(d *bp.Document, anchors map[string]bool) review {
	r := review{threads: map[string]int{}, deviations: map[string]bool{}, unseen: map[string]int{}}
	slugs := map[string]bool{}
	for _, h := range d.Headings() {
		slugs[h.Slug] = true
	}
	var unseen map[string]bool
	if b.o.Unseen != nil {
		unseen = b.o.Unseen(d)
	}
	for _, it := range d.Items() {
		e := it.Entry
		if e == nil || (e.Kind != "comment" && e.Kind != "deviation") {
			continue
		}
		isNew := unseen[e.ID]
		if isNew {
			r.unseenAll++
		}
		if e.ReplyTo() != "" {
			if isNew && anchors[e.Anchor] {
				r.unseen[e.Anchor]++
			}
			continue
		}
		switch {
		case e.Anchor == "":
			r.general++
		case anchors[e.Anchor]:
			r.threads[e.Anchor]++
			if e.Kind == "deviation" {
				r.deviations[e.Anchor] = true
			}
			if isNew {
				r.unseen[e.Anchor]++
			}
		case slugs[e.Section()]:
			r.prose++
		default:
			r.orphaned++
		}
	}
	return r
}

// items adds the goals, invariants, terms and trace steps of a
// document's card.
func (b *graphBuilder) items(d *bp.Document) {
	cardID := b.cards[d]
	card := b.node(cardID)
	if card == nil || card.Placeholder {
		return
	}
	var add []GraphNode
	anchor := func(section, id string) string {
		if section == "" {
			return ""
		}
		return section + "#" + id
	}
	states := map[string]string{}
	if !d.IsDomain() {
		var walk func(ns []GoalNode)
		walk = func(ns []GoalNode) {
			for _, n := range ns {
				if n.Own {
					states[n.Kind+":"+n.ID] = n.State
				}
				walk(n.Claimants)
			}
		}
		walk(GoalTree(d, b.o.Docs))
	}
	for _, g := range d.Goals() {
		add = append(add, GraphNode{ID: cardID + "/goal:" + g.ID, Kind: GraphGoal, Card: cardID, Item: g.ID, Text: g.Text, State: states[NodeGoal+":"+g.ID], Anchor: anchor(g.Section, g.ID)})
	}
	gaps := map[string][]string{}
	if len(d.Invariants()) > 0 {
		for _, r := range Matrix(d, domainContext(d, b.o.Domains, b.o.Docs), b.o.Docs) {
			if r.Domain == "" {
				gaps[r.ID] = r.Gaps
			}
		}
	}
	for _, v := range d.Invariants() {
		n := GraphNode{ID: cardID + "/invariant:" + v.ID, Kind: GraphInvariant, Card: cardID, Item: v.ID, Text: v.Statement, State: b.itemState(d, v), Anchor: anchor(v.Section, v.ID)}
		n.Markers = append(n.Markers, gaps[v.ID]...)
		add = append(add, n)
	}
	for _, t := range d.Glossary() {
		add = append(add, GraphNode{ID: cardID + "/term:" + t.Term, Kind: GraphTerm, Card: cardID, Item: t.Term, Text: t.Definition})
	}
	var extra map[int][]bp.Divergence
	if b.o.Divergences != nil {
		extra = b.o.Divergences(d)
	}
	for _, t := range d.Traces() {
		if !t.Valid() {
			continue
		}
		divs := slices.Concat(b.divs[d][t.Index], extra[t.Index])
		for _, s := range t.Nodes {
			n := GraphNode{ID: stepKey(cardID, t.Index, s.ID), Kind: GraphStep, Card: cardID, Item: s.ID, Text: s.Text, State: s.Change, Trace: t.Index + 1, Lane: s.Lane, Ref: s.Ref, Anchor: anchor(t.Section, s.ID), Lanes: t.Lanes}
			for _, dv := range divs {
				if dv.Node == s.ID {
					n.Markers = append(n.Markers, MarkDivergence+dv.Class)
					n.Divergences = append(n.Divergences, dv)
				}
			}
			add = append(add, n)
		}
	}
	anchors := map[string]bool{}
	for _, n := range add {
		if n.Anchor != "" {
			anchors[n.Anchor] = true
		}
	}
	rv := b.reviewOf(d, anchors)
	card.Prose, card.General, card.Orphaned, card.New = rv.prose, rv.general, rv.orphaned, rv.unseenAll
	for _, n := range add {
		if n.Anchor != "" {
			n.Threads = rv.threads[n.Anchor]
			if rv.deviations[n.Anchor] {
				n.Markers = append(n.Markers, MarkDeviation)
			}
			n.New = rv.unseen[n.Anchor]
		}
		b.add(n)
	}
}

func stepKey(card string, trace int, id string) string {
	return fmt.Sprintf("%s/step:%d:%s", card, trace+1, id)
}

// invariantNode resolves an invariant reference written in d: its own, a
// plan node's above (parent#), or a domain node's.
func (b *graphBuilder) invariantNode(d *bp.Document, ref string) string {
	r, ok := bp.ParseInvRef(ref)
	if !ok {
		return ""
	}
	switch {
	case r.Domain == "" || d.ItemFor(r) != nil:
		return b.cards[d] + "/invariant:" + r.ID
	case r.IsParent():
		for _, a := range b.up[d] {
			if a.Invariant(r.ID) != nil {
				return b.cards[a] + "/invariant:" + r.ID
			}
		}
	default:
		if n := b.domains[r.Domain]; n != nil {
			return b.cards[n] + "/invariant:" + r.ID
		}
	}
	return ""
}

// links adds the item edges written in d.
func (b *graphBuilder) links(d *bp.Document) {
	cardID := b.cards[d]
	if n := b.node(cardID); n == nil || n.Placeholder {
		return
	}
	for _, c := range d.GoalClaims() {
		from := cardID + "/goal:" + c.ID
		if c.Step {
			from = stepKey(cardID, c.Trace, c.ID)
		}
		ref, ok := bp.ParseInvRef(c.Ref)
		switch {
		case !ok:
		case ref.Domain == "":
			b.edge(GraphEdge{From: from, To: cardID + "/goal:" + ref.ID, Kind: EdgeRealizes})
		case ref.IsParent():
			// The nearest plan node above that has the goal.
			for _, a := range b.up[d] {
				if a.Goal(ref.ID) != nil {
					b.edge(GraphEdge{From: from, To: b.cards[a] + "/goal:" + ref.ID, Kind: EdgeRealizes})
					break
				}
			}
		}
	}
	for _, t := range d.Traces() {
		if !t.Valid() {
			continue
		}
		for _, s := range t.Nodes {
			from := stepKey(cardID, t.Index, s.ID)
			for _, r := range s.Realizes {
				b.edge(GraphEdge{From: from, To: stepKey(cardID, t.Index, r), Kind: EdgeStep})
			}
			for _, g := range s.Guards {
				if to := b.invariantNode(d, g); to != "" {
					b.edge(GraphEdge{From: from, To: to, Kind: EdgeGuards})
				}
			}
		}
	}
}

// elsewhere gives each invariant the guarding steps no edge says: those of
// plans that are not drawn.
func (b *graphBuilder) elsewhere(docs []*bp.Document) {
	if !slices.ContainsFunc(docs, Guardable) {
		return
	}
	g := NewStandings(b.o.Domains, b.o.Docs).Guards()
	drawn := map[string]bool{}
	for _, e := range b.g.Edges {
		if e.Kind == EdgeGuards {
			drawn[e.From+" "+e.To] = true
		}
	}
	for _, d := range docs {
		undrawn := func(steps []Guard, to string) (out []Guard) {
			for _, s := range steps {
				card := "plan:file:" + s.Doc
				if s.KalkaID != "" {
					card = "plan:" + s.KalkaID
				}
				if !drawn[stepKey(card, s.Trace, s.Node)+" "+to] {
					out = append(out, s)
				}
			}
			return out
		}
		now, built := g.Of(d)
		for _, v := range d.Invariants() {
			if n := b.node(b.cards[d] + "/invariant:" + v.ID); n != nil {
				n.GuardedBy, n.GuardedWhenBuiltBy = undrawn(now[v.ID], n.ID), undrawn(built[v.ID], n.ID)
			}
		}
	}
}

// openItems lists what needs a person, card by card, and counts it on
// each card. Reader-dependent divergences (unresolved and stale
// references) are markers only: they depend on the reader's plugins.
func (b *graphBuilder) openItems(docs []*bp.Document) {
	for _, d := range docs {
		cardID := b.cards[d]
		card := b.node(cardID)
		if card == nil || card.Placeholder {
			continue
		}
		readerDependent := map[string]bool{}
		if b.o.Divergences != nil {
			for _, divs := range b.o.Divergences(d) {
				for _, dv := range divs {
					readerDependent[dv.Class+":"+dv.Node] = true
				}
			}
		}
		graphDivs := map[string][]bp.Divergence{}
		for i, divs := range b.divs[d] {
			for _, dv := range divs {
				k := stepKey(cardID, i, dv.Node)
				graphDivs[k] = append(graphDivs[k], dv)
			}
		}
		count := 0
		for i := range b.g.Nodes {
			n := &b.g.Nodes[i]
			if n.Card != cardID {
				continue
			}
			var add []OpenItem
			switch n.Kind {
			case GraphGoal:
				if n.State == GoalUnclaimed && GoalsExpected(d, b.o.Docs) {
					add = append(add, OpenItem{Kind: "unclaimed", Text: "goal " + n.Item + ": " + rules.GoalUnclaimed + ": nothing realizes it yet"})
				}
			case GraphInvariant:
				if hasMarker(n.Markers, MarkUnguarded) {
					add = append(add, OpenItem{Kind: MarkUnguarded, Text: "invariant " + n.Item + ": " + rules.InvariantUnguarded + ": no step of this plan guards it"})
				}
			case GraphStep:
				for _, dv := range graphDivs[n.ID] {
					if dv.Quiet() {
						continue
					}
					add = append(add, OpenItem{Kind: dv.Class, Text: "step " + n.Item + ": " + dv.Text()})
				}
			}
			for _, o := range add {
				o.Node, o.Card = n.ID, cardID
				b.g.Open = append(b.g.Open, o)
				count++
			}
		}
		card.Open = count
	}
}

// itemState is what a blueprint's invariant does to the domain, as
// the canvas marks it: new or changed; "" for a plan-local one and for a
// domain's own.
func (b *graphBuilder) itemState(d *bp.Document, v bp.Invariant) string {
	if d.IsDomain() || v.For == "" {
		return ""
	}
	return ItemKind(v, domainContext(d, b.o.Domains, b.o.Docs))
}
