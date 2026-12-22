package blueprint

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Contracts in traces (docs/trace.md 3 and 5.5): what must hold before a
// step runs (requires), what holds once it is done (ensures), what no
// longer does (ends), and the glossary terms it modifies (changes). kalka compares names and walks the
// graph; it never reads a condition's text.

// advisedCondition is the advised length of a condition's text.
const advisedCondition = 100

// Condition is a fact the steps of a trace block name in requires,
// ensures and ends. It belongs to its block; the same name in two lanes is the same
// fact at each lane's level.
type Condition struct {
	Name string `json:"name"`
	// Text is what holds, "" when the block says it nowhere (T027).
	Text string `json:"text,omitempty"`
	// Node is the first step that names it, Line where.
	Node string `json:"node"`
	Line int    `json:"line"`
}

// Assumption is what one lane takes from outside: the conditions its live
// steps require and none of them ensures, in the order the block names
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
// Without them a trace has none of the contract classes.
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

// contracts reads a step's requires, ensures, ends and changes (T014,
// T011, T025, T028, T029).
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
			p.warn("T014", n.ID, a.Line, "%s names %s twice", a.Keyword, a.Value)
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
			p.warn("T025", n.ID, a.Line, "condition %s already has a text: %s; this one is ignored, so write %s %s alone", a.Value, c.Text, a.Keyword, a.Value)
		default:
			c.Text = a.Label
			if l := utf8.RuneCountInString(a.Label); l > advisedCondition {
				p.warn("T011", n.ID, a.Line, "the text of condition %s has %d characters; keep it under %d", a.Value, l, advisedCondition)
			}
		}
	}
	for _, c := range n.Requires {
		if slices.Contains(n.Ensures, c) {
			p.warn("T028", n.ID, n.Line, "%s is both required and ensured; a step's own ensures never meets its requires, so keep one, or say in why that the step keeps it", c)
		}
	}
	for _, c := range n.Ends {
		if slices.Contains(n.Ensures, c) {
			p.warn("T029", n.ID, n.Line, "%s is both ended and ensured; it holds once the step is done, so drop ends %s, or split the step where it does not hold in between", c, c)
		}
	}
	for _, a := range it.all("changes") {
		if slices.ContainsFunc(n.Changes, func(v string) bool { return PhraseKey(v) == PhraseKey(a.Value) }) {
			p.warn("T014", n.ID, a.Line, "changes names %s twice", a.Value)
			continue
		}
		n.Changes = append(n.Changes, a.Value)
	}
}

// conditionNotes are the conditions no line of the block gives a text
// (T027).
func (p *traceParser) conditionNotes() {
	for _, c := range p.conds {
		if c.Text == "" {
			p.note("T027", c.Node, c.Line, "condition %s has no text; say once what holds, e.g. ensures %s: the loan is closed", c.Name, c.Name)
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
// requires and no live step of it ensures.
func assumed(t *Trace, lane string) []string {
	required, ensured := map[string]bool{}, map[string]bool{}
	for i := range t.Nodes {
		n := &t.Nodes[i]
		if n.Lane != lane || !n.Live() {
			continue
		}
		for _, c := range n.Requires {
			required[c] = true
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
// that hold on every route to it. next has no cycles, so one pass in flow
// order is enough; back edges take no part. A start has those its lane
// assumes, and a removed node passes conditions through and changes none.
func established(t *Trace) map[string]map[string]bool {
	preds, takes := predecessors(t), map[string][]string{}
	for _, a := range assumptions(t) {
		takes[a.Lane] = a.Conditions
	}
	left, next := map[string]int{}, map[string][]string{}
	var ready []string
	for _, n := range t.Nodes {
		left[n.ID] = len(preds[n.ID])
		if left[n.ID] == 0 {
			ready = append(ready, n.ID)
		}
		for _, e := range n.Next {
			next[n.ID] = append(next[n.ID], e.To)
		}
	}
	in, out := map[string]map[string]bool{}, map[string]map[string]bool{}
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		s := map[string]bool{}
		if len(preds[id]) == 0 {
			for _, c := range takes[t.Node(id).Lane] {
				s[c] = true
			}
		}
		for i, p := range preds[id] {
			for c := range out[p] {
				if i == 0 {
					s[c] = true
				}
			}
			for c := range s {
				if !out[p][c] {
					delete(s, c)
				}
			}
		}
		in[id] = s
		o := s
		if n := t.Node(id); n.Live() && len(n.Ensures)+len(n.Ends) > 0 {
			o = map[string]bool{}
			for c := range s {
				o[c] = true
			}
			for _, c := range n.Ends {
				delete(o, c)
			}
			for _, c := range n.Ensures {
				o[c] = true
			}
		}
		out[id] = o
		for _, m := range next[id] {
			if left[m]--; left[m] == 0 {
				ready = append(ready, m)
			}
		}
	}
	return in
}

// predecessors are the nodes whose next names each node, in block order.
func predecessors(t *Trace) map[string][]string {
	out := map[string][]string{}
	for _, n := range t.Nodes {
		for _, e := range n.Next {
			out[e.To] = append(out[e.To], n.ID)
		}
	}
	return out
}

// contractDivergences are the contract classes that need only the block:
// unestablished, dropped and partly-reached, in that order, each by the
// block position of its node, then by lane (docs/trace.md 5.5).
func contractDivergences(t *Trace) []Divergence {
	if !t.UsesContracts() {
		return nil
	}
	g := newGraph(t)
	preds := predecessors(t)
	in := established(t)
	takes := map[string][]string{}
	for _, a := range t.Assumes {
		takes[a.Lane] = a.Conditions
	}
	var out []Divergence
	add := func(class, node string, nodes []string, lane string, names ...string) {
		out = append(out, Divergence{Class: class, Node: node, Nodes: nodes, Lane: lane, Detail: strings.Join(names, ", "), Names: names})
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
			// A start of a lane that assumes c has it.
			before := walk([]string{s.ID}, preds, func(id string) bool {
				n := t.Node(id)
				return id != s.ID && n.Live() && slices.Contains(n.Ensures, c)
			})
			add(DivUnestablished, s.ID, g.pick(func(id string) bool {
				n := t.Node(id)
				return before[id] && (len(preds[id]) == 0 && !slices.Contains(takes[n.Lane], c) ||
					id != s.ID && n.Live() && slices.Contains(n.Ends, c))
			}), "", c)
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
				add(DivDropped, m.ID, r, t.Lanes[l], missing...)
			}
		}
	}
	// Partly reached: a route of the first lane, start to end, on which no
	// live step realizes the goal.
	next := map[string][]string{}
	for _, n := range t.Nodes {
		for _, e := range n.Next {
			next[n.ID] = append(next[n.ID], e.To)
		}
	}
	starts := g.pick(func(id string) bool { return g.lane(id) == 0 && len(preds[id]) == 0 })
	seen := map[string]bool{}
	for i := range t.Nodes {
		s := &t.Nodes[i]
		if !s.Live() {
			continue
		}
		for _, goal := range s.Goals {
			if seen[goal] {
				continue
			}
			seen[goal] = true
			missed := walk(starts, next, func(id string) bool {
				n := t.Node(id)
				return n.Live() && slices.Contains(n.Goals, goal)
			})
			if ends := g.pick(func(id string) bool { return missed[id] && len(next[id]) == 0 }); len(ends) > 0 {
				add(DivPartlyReached, s.ID, ends, "", goal)
			}
		}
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
