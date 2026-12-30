package blueprint

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/golbinski/kalka/internal/rules"
)

// Contracts in traces (docs/trace.md 3 and 5.5): what must hold before a
// step runs (requires), what holds once it is done (ensures), what no
// longer does (ends), and the glossary terms it modifies (changes). kalka
// compares names and walks the graph; it never reads a condition's text.

// advisedCondition is the advised length of a condition's text.
const advisedCondition = 100

// Condition is a fact the steps of a trace block name in requires,
// ensures and ends. It belongs to its block; the same name in two lanes is the same
// fact at each lane's level.
type Condition struct {
	Name string `json:"name"`
	// Text is what holds, "" when the block says it nowhere
	// (condition-without-text).
	Text string `json:"text,omitempty"`
	// TextNode and TextBy are the line that gives the text: its step and
	// keyword.
	TextNode string `json:"text_node,omitempty"`
	TextBy   string `json:"text_by,omitempty"`
	// Node is the first step that names it, Line where.
	Node string `json:"node"`
	Line int    `json:"line"`
}

// Assumption is what one lane takes from outside: the conditions its live
// steps require and no step of it ensures, in the order the block names
// them.
type Assumption struct {
	Lane       string   `json:"lane"`
	Conditions []string `json:"conditions"`
}

// Condition returns the block's condition of this name, or nil.
func (t *Trace) Condition(name string) *Condition {
	for i := range t.Conditions {
		if t.Conditions[i].Name == name {
			return &t.Conditions[i]
		}
	}
	return nil
}

// UsesContracts reports whether a step has requires, ensures, ends or changes.
// Without them a trace has none of the contract classes but partly-reached.
func (t *Trace) UsesContracts() bool {
	return slices.ContainsFunc(t.Nodes, func(n TraceNode) bool {
		return len(n.Requires)+len(n.Ensures)+len(n.Ends)+len(n.Changes) > 0
	})
}

// HasCondition reports whether slug#name names a condition of a trace
// block under that heading: a comment anchor.
func (d *Document) HasCondition(slug, name string) bool {
	for i := range d.traces {
		if t := &d.traces[i]; t.Section == slug && t.Condition(name) != nil {
			return true
		}
	}
	return false
}

// contracts reads a step's requires, ensures, ends and changes
// (reference-repeated, text-too-long, condition-text-repeated,
// condition-required-and-ensured, condition-ended-and-ensured).
func (p *traceParser) contracts(n *TraceNode, it langItem) {
	// In the order of the lines, whichever the keyword: a condition is
	// declared where its name first has a text.
	for _, a := range it.Attrs {
		var to *[]string
		switch a.Keyword {
		case "requires":
			to = &n.Requires
		case "ensures":
			to = &n.Ensures
		case "ends":
			to = &n.Ends
		default:
			continue
		}
		if slices.Contains(*to, a.Value) {
			p.warn(rules.ReferenceRepeated, n.ID, a.Line, "%s names %s twice", a.Keyword, a.Value)
		} else {
			*to = append(*to, a.Value)
		}
		i := slices.IndexFunc(p.conds, func(c Condition) bool { return c.Name == a.Value })
		if i < 0 {
			i = len(p.conds)
			p.conds = append(p.conds, Condition{Name: a.Value, Node: n.ID, Line: a.Line})
		}
		switch c := &p.conds[i]; {
		case a.Label == "":
		case c.Text != "":
			p.warn(rules.ConditionTextRepeated, n.ID, a.Line, "condition %s already has a text: %s; this one is ignored, so write %s %s alone", a.Value, c.Text, a.Keyword, a.Value)
		default:
			c.Text, c.TextNode, c.TextBy = a.Label, n.ID, a.Keyword
			if l := utf8.RuneCountInString(a.Label); l > advisedCondition {
				p.warn(rules.TextTooLong, n.ID, a.Line, "the text of condition %s has %d characters; keep it under %d", a.Value, l, advisedCondition)
			}
		}
	}
	for _, c := range n.Requires {
		if slices.Contains(n.Ensures, c) {
			p.warn(rules.ConditionRequiredAndEnsured, n.ID, n.Line, "%s is both required and ensured; a step's own ensures never meets its requires, so keep one, or say in why that the step keeps it", c)
		}
	}
	for _, c := range n.Ends {
		if slices.Contains(n.Ensures, c) {
			p.warn(rules.ConditionEndedAndEnsured, n.ID, n.Line, "%s is both ended and ensured; it holds once the step is done, so drop ends %s, or split the step where it does not hold in between", c, c)
		}
	}
	for _, a := range it.all("changes") {
		if slices.ContainsFunc(n.Changes, func(v string) bool { return PhraseKey(v) == PhraseKey(a.Value) }) {
			p.warn(rules.ReferenceRepeated, n.ID, a.Line, "changes names %s twice", a.Value)
			continue
		}
		n.Changes = append(n.Changes, a.Value)
	}
}

// conditionNotes are the conditions no line of the block gives a text
// (condition-without-text).
func (p *traceParser) conditionNotes() {
	for _, c := range p.conds {
		if c.Text == "" {
			p.note(rules.ConditionWithoutText, c.Node, c.Line, "condition %s has no text; say once what holds, e.g. ensures %s: the loan is closed", c.Name, c.Name)
		}
	}
}

// assumptions are assumed(L) for each lane that has any.
func assumptions(t *Trace) []Assumption {
	var out []Assumption
	for _, l := range t.Lanes {
		if cs := assumed(t, l); len(cs) > 0 {
			out = append(out, Assumption{Lane: l, Conditions: cs})
		}
	}
	return out
}

// assumed is assumed(L): the conditions some live step of the lane
// requires and no step of it ensures. A removed step counts here: what it
// made true does not come from outside, so without it there is a gap.
func assumed(t *Trace, lane string) []string {
	required, ensured := map[string]bool{}, map[string]bool{}
	for i := range t.Nodes {
		n := &t.Nodes[i]
		if n.Lane != lane {
			continue
		}
		for _, c := range n.Requires {
			required[c] = required[c] || n.Live()
		}
		for _, c := range n.Ensures {
			ensured[c] = true
		}
	}
	var out []string
	for _, c := range t.Conditions {
		if required[c.Name] && !ensured[c.Name] {
			out = append(out, c.Name)
		}
	}
	return out
}

// established is IN of docs/trace.md 3: for each node, the conditions
// that hold on every route to it. A route may go round a loop, so the
// equations can have several solutions; the greatest is meant. It is
// reached from above: every node but a start begins with all conditions,
// and what does not hold is taken away until nothing changes. From empty
// sets, a condition true all the way round a loop would be missing.
func established(t *Trace) map[string]map[string]bool {
	preds, start, takes := predecessors(t), starts(t), map[string][]string{}
	for _, a := range assumptions(t) {
		takes[a.Lane] = a.Conditions
	}
	in := map[string]map[string]bool{}
	for _, n := range t.Nodes {
		in[n.ID] = map[string]bool{}
		for _, c := range t.Conditions {
			if !start[n.ID] || slices.Contains(takes[n.Lane], c.Name) {
				in[n.ID][c.Name] = true
			}
		}
	}
	// after is whether c is in OUT of the node.
	after := func(id, c string) bool {
		n := t.Node(id)
		if n.Live() && slices.Contains(n.Ensures, c) {
			return true
		}
		return in[id][c] && !(n.Live() && slices.Contains(n.Ends, c))
	}
	for changed := true; changed; {
		changed = false
		for _, n := range t.Nodes {
			for _, c := range t.Conditions {
				if in[n.ID][c.Name] && slices.ContainsFunc(preds[n.ID], func(p string) bool { return !after(p, c.Name) }) {
					delete(in[n.ID], c.Name)
					changed = true
				}
			}
		}
	}
	return in
}

// predecessors are the nodes whose next or back names each node, in block
// order: one edge back along a route.
func predecessors(t *Trace) map[string][]string {
	out := map[string][]string{}
	for _, n := range t.Nodes {
		for _, e := range slices.Concat(n.Next, n.Back) {
			out[e.To] = append(out[e.To], n.ID)
		}
	}
	return out
}

// starts are the nodes no next edge leads to. A back edge may.
func starts(t *Trace) map[string]bool {
	out := map[string]bool{}
	for _, n := range t.Nodes {
		out[n.ID] = true
	}
	for _, n := range t.Nodes {
		for _, e := range n.Next {
			delete(out, e.To)
		}
	}
	return out
}

// contractDivergences are the contract classes that need only the block:
// unestablished, dropped, assumed and partly-reached (docs/trace.md 5.5).
func contractDivergences(t *Trace) []Divergence {
	g := newGraph(t)
	preds, start := predecessors(t), starts(t)
	in := established(t)
	takes := map[string][]string{}
	for _, a := range t.Assumes {
		takes[a.Lane] = a.Conditions
	}
	var out []Divergence
	add := func(class, node string, nodes []string, lane string, route []RouteStep, names ...string) {
		out = append(out, Divergence{Class: class, Node: node, Nodes: nodes, Lane: lane, Detail: strings.Join(names, ", "), Names: names, Route: route})
	}
	for i := range t.Nodes {
		s := &t.Nodes[i]
		if !s.Live() {
			continue
		}
		for _, c := range s.Requires {
			if in[s.ID][c] {
				continue
			}
			// Where c is missing from: back from s, never through a live
			// step that ensures it, to a start or to a step that ends it.
			// A start of a lane that assumes c has it. s itself is before s
			// only where a loop leads from it to it.
			before := walk(preds[s.ID], preds, func(id string) bool {
				n := t.Node(id)
				return n.Live() && slices.Contains(n.Ensures, c)
			})
			add(DivUnestablished, s.ID, g.pick(func(id string) bool {
				n := t.Node(id)
				return (id == s.ID || before[id]) && start[id] && !slices.Contains(takes[n.Lane], c) ||
					before[id] && n.Live() && slices.Contains(n.Ends, c)
			}), "", g.routeWithout(s, c, start, slices.Contains(takes[s.Lane], c)), c)
		}
	}
	for i := range t.Nodes {
		m := &t.Nodes[i]
		if !m.Live() || len(m.Ensures) == 0 {
			continue
		}
		for l := g.lane(m.ID) + 1; l < len(t.Lanes); l++ {
			r := g.real(m.ID, l)
			if len(r) == 0 {
				continue
			}
			var missing []string
			for _, c := range m.Ensures {
				if !slices.ContainsFunc(r, func(id string) bool { return slices.Contains(t.Node(id).Ensures, c) }) {
					missing = append(missing, c)
				}
			}
			if len(missing) > 0 {
				add(DivDropped, m.ID, r, t.Lanes[l], nil, missing...)
			}
		}
	}
	// Assumed: a condition that only the outside can make true, at the first
	// step that a route comes to from a start that does not say it. Where it
	// was ended on the way the step is unestablished, and that says it.
	type fact struct{ lane, cond string }
	asked := map[fact]bool{}
	for i := range t.Nodes {
		s := &t.Nodes[i]
		if !s.Live() || start[s.ID] {
			continue
		}
		for _, c := range s.Requires {
			if asked[fact{s.Lane, c}] || !in[s.ID][c] || !slices.Contains(takes[s.Lane], c) {
				continue
			}
			before := walk(preds[s.ID], preds, func(string) bool { return false })
			if from := g.pick(func(id string) bool { return before[id] && start[id] && !slices.Contains(t.Node(id).Requires, c) }); len(from) > 0 {
				asked[fact{s.Lane, c}] = true
				add(DivAssumed, s.ID, from, s.Lane, nil, c)
			}
		}
	}
	// Partly reached: a route of the first lane, start to end, that passes no
	// live step that realizes a goal. It asks only where some step does.
	reaches := func(id string) bool {
		n := t.Node(id)
		return n.Live() && g.lane(id) == 0 && len(n.Goals) > 0
	}
	if !slices.ContainsFunc(t.Nodes, func(n TraceNode) bool { return reaches(n.ID) }) {
		return out
	}
	flow := map[string][]string{}
	for _, n := range t.Nodes {
		for _, e := range slices.Concat(n.Next, n.Back) {
			flow[n.ID] = append(flow[n.ID], e.To)
		}
	}
	missed := walk(g.pick(func(id string) bool { return g.lane(id) == 0 && start[id] }), flow, reaches)
	for _, end := range g.pick(func(id string) bool { return missed[id] && len(t.Node(id).Next) == 0 }) {
		add(DivPartlyReached, end, nil, "", g.routeTo(end, start, reaches))
	}
	return out
}

// walk is every node reached from the given ones along adj without
// entering a node stop says yes to.
func walk(from []string, adj map[string][]string, stop func(string) bool) map[string]bool {
	seen := map[string]bool{}
	stack := slices.Clone(from)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[id] || stop(id) {
			continue
		}
		seen[id] = true
		stack = append(stack, adj[id]...)
	}
	return seen
}

// pick are the nodes keep says yes to, in block order.
func (g *graph) pick(keep func(string) bool) []string {
	var out []string
	for _, n := range g.t.Nodes {
		if keep(n.ID) {
			out = append(out, n.ID)
		}
	}
	return out
}
