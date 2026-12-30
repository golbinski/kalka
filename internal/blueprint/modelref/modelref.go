// Package modelref is a second implementation of a trace's rules and
// divergences, written from docs/core-model.md, sections 5 and 6, and not
// from the program: relations are tables of yes and no, and every set is
// its formula, with no attempt to be quick. What the model leaves open, the
// other nodes a record names and the order of the list, follows the
// definitions of docs/trace.md, 5.2 and 5.5.
//
// Only tests use it: they compare it with the program (property K4). It
// must not import the program or be changed to agree with it: where the
// two differ, the document decides.
package modelref

import (
	"slices"

	"github.com/golbinski/kalka/internal/rules"
)

// Trace is a trace block as its author writes it.
type Trace struct {
	Lanes []string
	Steps []Step
	// Invariants are the document's own, in order.
	Invariants []Invariant
}

// Step is one step, with its attributes in the order written.
type Step struct {
	ID, Lane          string
	Next, Back        []Edge
	Realizes, Goals   []string
	Change, Why       string
	Requires, Ensures []string
	Ends              []string
	Changes, Guards   []string
}

// Edge is a next or back edge, with a label or none.
type Edge struct{ To, Label string }

// Invariant is an id and the terms its statement mentions.
type Invariant struct {
	ID       string
	Mentions []string
}

// Record is a divergence.
type Record struct {
	Class, Node string
	Nodes       []string
	Lane        string
	Names       []string
	// Route is where the problem of unestablished or partly-reached shows.
	Route []RouteStep
}

// RouteStep is a step on a route and the edge that leads to it: next, back,
// or none for the first.
type RouteStep struct{ Step, By string }

// Finding is a rule that a trace breaks and what it is about: a step, or for
// lane-empty and lane-disconnected a lane, for condition-without-text a
// condition, and for many-steps nothing.
type Finding struct{ Rule, On string }

type (
	set []bool   // of steps, by place in the block
	rel [][]bool // from a step to a step
)

// model holds the relations of section 5 for one block.
type model struct {
	t                    Trace
	n                    int
	next, back, realizes rel
	prec                 rel // ^next
	live                 set
	R                    rel // realizes between live steps
	reach                rel // ^R
	missing              bool
}

func newRel(n int) rel {
	r := make(rel, n)
	for i := range r {
		r[i] = make([]bool, n)
	}
	return r
}

// closure is ^r.
func (r rel) closure() rel {
	c := newRel(len(r))
	for i := range r {
		copy(c[i], r[i])
	}
	for k := range c {
		for i := range c {
			for j := range c {
				c[i][j] = c[i][j] || c[i][k] && c[k][j]
			}
		}
	}
	return c
}

func (r rel) converse() rel {
	c := newRel(len(r))
	for i := range r {
		for j := range r {
			c[j][i] = r[i][j]
		}
	}
	return c
}

func (r rel) or(s rel) rel {
	c := newRel(len(r))
	for i := range r {
		for j := range r {
			c[i][j] = r[i][j] || s[i][j]
		}
	}
	return c
}

// within is from <: r :> to.
func (r rel) within(from, to set) rel {
	c := newRel(len(r))
	for i := range r {
		for j := range r {
			c[i][j] = from[i] && r[i][j] && to[j]
		}
	}
	return c
}

func (m *model) set(keep func(i int) bool) set {
	s := make(set, m.n)
	for i := range s {
		s[i] = keep(i)
	}
	return s
}

func (s set) some() bool { return slices.Contains(s, true) }

func (s set) count() int {
	n := 0
	for _, in := range s {
		if in {
			n++
		}
	}
	return n
}

func (m *model) ids(s set) []string {
	var out []string
	for i, in := range s {
		if in {
			out = append(out, m.t.Steps[i].ID)
		}
	}
	return out
}

// find is the first step of the id, -1 for none.
func (m *model) find(id string) int {
	return slices.IndexFunc(m.t.Steps, func(s Step) bool { return s.ID == id })
}

func build(t Trace) *model {
	m := &model{t: t, n: len(t.Steps)}
	table := func(targets func(Step) []string) rel {
		r := newRel(m.n)
		for i, s := range t.Steps {
			for _, id := range targets(s) {
				if j := m.find(id); j >= 0 {
					r[i][j] = true
				} else {
					m.missing = true
				}
			}
		}
		return r
	}
	m.next = table(func(s Step) []string { return targets(s.Next) })
	m.back = table(func(s Step) []string { return targets(s.Back) })
	m.realizes = table(func(s Step) []string { return s.Realizes })
	m.prec = m.next.closure()
	m.live = m.set(func(i int) bool { return t.Steps[i].Change != "removed" })
	m.R = m.realizes.within(m.live, m.live)
	m.reach = m.R.closure()
	return m
}

func targets(es []Edge) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.To)
	}
	return out
}

func (m *model) lane(i int) int { return slices.Index(m.t.Lanes, m.t.Steps[i].Lane) }

// real is what realizes step m in lane l, and up what step n realizes there.
func (m *model) real(s, l int) set {
	return m.set(func(i int) bool { return m.R[i][s] && m.lane(i) == l })
}
func (m *model) up(s, l int) set {
	return m.set(func(i int) bool { return m.R[s][i] && m.lane(i) == l })
}

// Errors are the rules of severity error that the trace breaks, sorted and
// each once. A trace with one is no trace: nothing else is computed for it.
func Errors(t Trace) []string {
	m := build(t)
	broken := map[string]bool{
		rules.TooManyLanes: len(t.Lanes) < 1 || len(t.Lanes) > 5,
		rules.NoSteps:      len(t.Steps) == 0,
		rules.TooManySteps: len(t.Steps) > 40,
		rules.UnknownStep:  m.missing,
	}
	for i, l := range t.Lanes {
		if slices.Index(t.Lanes, l) != i {
			broken[rules.LaneNameInvalid] = true
		}
	}
	for i, s := range t.Steps {
		if m.find(s.ID) != i {
			broken[rules.NameUsedTwice] = true
		}
		if m.next[i][i] {
			broken[rules.NextToItself] = true
		}
		if m.prec[i][i] {
			broken[rules.NextCycle] = true
		}
		if len(s.Goals) > 0 && m.lane(i) != 0 {
			broken[rules.RealizesNotAbove] = true
		}
		for j := range t.Steps {
			if (m.next[i][j] || m.back[i][j]) && m.lane(i) != m.lane(j) {
				broken[rules.EdgeAcrossLanes] = true
			}
			if m.back[i][j] && i != j && !m.prec[j][i] {
				broken[rules.BackGoesForward] = true
			}
			if m.realizes[i][j] && m.lane(j) >= m.lane(i) {
				broken[rules.RealizesNotAbove] = true
			}
		}
	}
	var out []string
	for rule, is := range broken {
		if is {
			out = append(out, rule)
		}
	}
	slices.Sort(out)
	return out
}

// Findings are the warnings and notes of a valid trace.
func Findings(t Trace) []Finding {
	m := build(t)
	var out []Finding
	add := func(rule, on string) { out = append(out, Finding{rule, on}) }
	flow := m.next.or(m.back)
	joined := flow.or(flow.converse()).closure()
	for l, name := range t.Lanes {
		in := m.set(func(i int) bool { return m.lane(i) == l })
		if !in.some() {
			add(rules.LaneEmpty, name)
		}
		pieces := false
		for a := range in {
			for b := range in {
				if in[a] && in[b] && m.live[a] && m.live[b] && a != b && !joined[a][b] {
					pieces = true
				}
			}
		}
		if pieces {
			add(rules.LaneDisconnected, name)
		}
	}
	if m.n > 20 {
		add(rules.ManySteps, "")
	}
	named := map[string]bool{}
	for i, s := range t.Steps {
		if m.live[i] && m.lane(i) != 0 && !set(m.R[i]).some() && s.Why == "" {
			add(rules.StepWithoutWhy, s.ID)
		}
		if some, all := labelled(s.Next); set(m.next[i]).count() > 1 && some && !all {
			add(rules.NextUnlabelled, s.ID)
		}
		redundant := false
		for a := range t.Steps {
			for k := range t.Steps {
				if a != k && m.R[i][a] && m.R[i][k] && m.reach[k][a] {
					redundant = true
				}
			}
		}
		if redundant {
			add(rules.RealizesRedundant, s.ID)
		}
		if _, all := labelled(s.Back); !all {
			add(rules.BackUnlabelled, s.ID)
		}
		for _, c := range slices.Concat(s.Requires, s.Ensures, s.Ends) {
			if NoText(c) && !named[c] {
				named[c] = true
				add(rules.ConditionWithoutText, c)
			}
		}
		if slices.ContainsFunc(s.Requires, func(c string) bool { return slices.Contains(s.Ensures, c) }) {
			add(rules.ConditionRequiredAndEnsured, s.ID)
		}
		if slices.ContainsFunc(s.Ends, func(c string) bool { return slices.Contains(s.Ensures, c) }) {
			add(rules.ConditionEndedAndEnsured, s.ID)
		}
	}
	return out
}

// labelled says whether some of the steps the edges lead to, and whether
// all of them, are in the model's set of that name.
func labelled(es []Edge) (some, all bool) {
	all = true
	for _, e := range es {
		has := slices.ContainsFunc(es, func(o Edge) bool { return o.To == e.To && o.Label != "" })
		some, all = some || has, all && has
	}
	return some, all
}

// NoText says which conditions have no text: those whose name starts with x.
// The others are written with one where they are first named.
func NoText(cond string) bool { return cond[0] == 'x' }

// Divergences are the records of a valid trace, in the order of
// docs/trace.md, 5.2 and 5.5.
func Divergences(t Trace) []Record {
	m := build(t)
	// Both lists are by class and then by step: taken step by step, the
	// classes of each stay in order.
	all := append(m.graph(), m.contracts()...)
	var out []Record
	for _, s := range t.Steps {
		for _, r := range all {
			if r.Node == s.ID {
				out = append(out, r)
			}
		}
	}
	return out
}

func (m *model) graph() []Record {
	var out []Record
	lanes, last := m.t.Lanes, len(m.t.Lanes)-1
	id := func(i int) string { return m.t.Steps[i].ID }
	// each runs over the live steps in block order.
	each := func(do func(i int)) {
		for i := range m.t.Steps {
			if m.live[i] {
				do(i)
			}
		}
	}
	each(func(n int) {
		if m.lane(n) != 0 && !set(m.R[n]).some() {
			out = append(out, Record{Class: "implementation-only", Node: id(n)})
		}
	})
	each(func(s int) {
		if m.lane(s) != last && !m.set(func(i int) bool { return m.R[i][s] }).some() {
			out = append(out, Record{Class: "unrealized", Node: id(s)})
		}
	})
	each(func(n int) {
		for u := 0; u < m.lane(n); u++ {
			up := m.up(n, u)
			if up.count() < 2 {
				continue
			}
			// up(N, U) is in the order written, each once.
			var nodes []string
			for _, r := range m.t.Steps[n].Realizes {
				if up[m.find(r)] && !slices.Contains(nodes, r) {
					nodes = append(nodes, r)
				}
			}
			out = append(out, Record{Class: "merged", Node: id(n), Nodes: nodes, Lane: lanes[u]})
		}
	})
	each(func(s int) {
		for l := m.lane(s) + 1; l <= last; l++ {
			if r := m.real(s, l); r.count() >= 2 {
				out = append(out, Record{Class: "expanded", Node: id(s), Nodes: m.ids(r), Lane: lanes[l]})
			}
		}
	})
	each(func(s int) {
		for l := m.lane(s) + 1; l <= last; l++ {
			r := m.real(s, l)
			if r.count() < 2 {
				continue
			}
			x := slices.Index(m.set(func(x int) bool {
				after := m.set(func(i int) bool { return r[i] && m.prec[i][x] }).some()
				before := m.set(func(i int) bool { return r[i] && m.prec[x][i] }).some()
				return m.live[x] && !r[x] && m.lane(x) == l && set(m.R[x]).some() && after && before
			}), true)
			if x >= 0 {
				out = append(out, Record{Class: "scattered", Node: id(s), Nodes: append(m.ids(r), id(x)), Lane: lanes[l]})
			}
		}
	})
	inverted := make([]rel, len(lanes))
	for l := range lanes {
		inverted[l] = newRel(m.n)
		each(func(a int) {
			each(func(b int) {
				_, _, is := m.inverted(a, b, l)
				inverted[l][a][b] = is
			})
		})
	}
	each(func(a int) {
		for l := range lanes {
			each(func(b int) {
				if !inverted[l][a][b] {
					return
				}
				explained := m.set(func(c int) bool {
					return m.live[c] && m.lane(c) == m.lane(a) && m.prec[a][c] && m.prec[c][b] &&
						(inverted[l][a][c] || inverted[l][c][b])
				}).some()
				if !explained {
					rb, ra, _ := m.inverted(a, b, l)
					out = append(out, Record{Class: "reordered", Node: id(a), Nodes: []string{id(b), id(rb), id(ra)}, Lane: lanes[l]})
				}
			})
		}
	})
	each(func(s int) {
		for k := m.lane(s) + 1; k < last; k++ {
			between := func(n int) bool {
				return m.set(func(x int) bool { return m.live[x] && m.lane(x) == k && m.reach[n][x] && m.reach[x][s] }).some()
			}
			j := m.set(func(n int) bool { return m.R[n][s] && m.lane(n) > k && !between(n) })
			if j.some() {
				out = append(out, Record{Class: "skipped", Node: id(s), Nodes: m.ids(j), Lane: lanes[k]})
			}
		}
	})
	return out
}

// inverted says whether the pair a, b is inverted in lane l, with the first
// steps that show it.
func (m *model) inverted(a, b, l int) (rb, ra int, is bool) {
	if m.lane(a) != m.lane(b) || m.lane(a) >= l || !m.prec[a][b] {
		return 0, 0, false
	}
	as, bs := m.real(a, l), m.real(b, l)
	for y := range bs {
		for x := range as {
			if !bs[y] || !as[x] || x == y {
				continue
			}
			if m.prec[x][y] {
				return 0, 0, false
			}
			if m.prec[y][x] && !is {
				rb, ra, is = y, x, true
			}
		}
	}
	return rb, ra, is
}

func (m *model) contracts() []Record {
	steps := m.t.Steps
	start := m.set(func(i int) bool { return !m.set(func(p int) bool { return m.next[p][i] }).some() })
	end := m.set(func(i int) bool { return !set(m.next[i]).some() })
	all := m.set(func(int) bool { return true })

	var out []Record
	for i, s := range steps {
		for _, c := range unique(s.Requires) {
			provides := m.set(func(p int) bool { return m.live[p] && slices.Contains(steps[p].Ensures, c) })
			// open[c], the edges of the flow that leave steps not providing c. Back
			// along them, c is established unless one comes to a start
			// without c or, before i, to a step that ended it.
			open := m.next.or(m.back).within(not(provides), all).closure()
			without := m.set(func(p int) bool { return start[p] && !m.assumed(m.lane(p), c) })
			ended := m.set(func(p int) bool {
				return m.live[p] && slices.Contains(steps[p].Ends, c) && !slices.Contains(steps[p].Ensures, c)
			})
			from := m.set(func(p int) bool {
				return without[p] && (p == i || open[p][i]) || ended[p] && open[p][i]
			})
			if m.live[i] && from.some() {
				out = append(out, Record{Class: "unestablished", Node: s.ID, Nodes: m.ids(from), Names: []string{c},
					Route: m.best(m.lane(i), func(r []int) bool { return r[len(r)-1] == i && !m.holds(r, c) }, func(r []int) bool { return m.holds(r, c) })})
			}
		}
	}
	for i, s := range steps {
		for l := m.lane(i) + 1; l < len(m.t.Lanes); l++ {
			r := m.real(i, l)
			var miss []string
			for _, c := range unique(s.Ensures) {
				if !m.set(func(p int) bool { return r[p] && slices.Contains(steps[p].Ensures, c) }).some() {
					miss = append(miss, c)
				}
			}
			if m.live[i] && r.some() && len(miss) > 0 {
				out = append(out, Record{Class: "dropped", Node: s.ID, Nodes: m.ids(r), Lane: m.t.Lanes[l], Names: miss})
			}
		}
	}
	for i, s := range steps {
		for _, v := range m.t.Invariants {
			var ts []string
			for _, c := range unique(s.Changes) {
				if slices.Contains(v.Mentions, c) {
					ts = append(ts, c)
				}
			}
			if m.live[i] && len(ts) > 0 && !slices.Contains(s.Guards, v.ID) {
				out = append(out, Record{Class: "unguarded-change", Node: s.ID, Names: append([]string{v.ID}, ts...)})
			}
		}
	}
	reaching := m.set(func(p int) bool { return m.live[p] && m.lane(p) == 0 && len(steps[p].Goals) > 0 })
	misses := not(reaching)
	way := m.next.or(m.back).within(misses, misses).closure()
	for e, s := range steps {
		passed := m.set(func(b int) bool {
			return start[b] && misses[b] && m.lane(b) == 0 && (b == e || way[b][e])
		})
		if reaching.some() && end[e] && misses[e] && passed.some() {
			plain := func(r []int) bool { return !slices.ContainsFunc(r, func(p int) bool { return !misses[p] }) }
			out = append(out, Record{Class: "partly-reached", Node: s.ID,
				Route: m.best(0, func(r []int) bool { return r[len(r)-1] == e && plain(r) }, plain)})
		}
	}
	// assumed: c is wanted at a step that is no start, and going back from it
	// along any edge one comes to a start that does not name c. The first such
	// step of the lane that is not unestablished is asked.
	any := m.next.or(m.back).closure()
	asked := map[string]bool{}
	for i, s := range steps {
		for _, c := range unique(s.Requires) {
			silent := m.set(func(p int) bool { return start[p] && any[p][i] && !slices.Contains(steps[p].Requires, c) })
			gap := slices.ContainsFunc(out, func(r Record) bool { return r.Class == "unestablished" && r.Node == s.ID && r.Names[0] == c })
			if key := s.Lane + " " + c; m.live[i] && m.assumed(m.lane(i), c) && !start[i] && silent.some() && !gap && !asked[key] {
				asked[key] = true
				out = append(out, Record{Class: "assumed", Node: s.ID, Nodes: m.ids(silent), Lane: s.Lane, Names: []string{c}})
			}
		}
	}
	return out
}

// holds says whether c holds when the route comes to its last step.
func (m *model) holds(route []int, c string) bool {
	is := m.assumed(m.lane(route[0]), c)
	for _, p := range route[:len(route)-1] {
		if s := m.t.Steps[p]; m.live[p] {
			is = slices.Contains(s.Ensures, c) || is && !slices.Contains(s.Ends, c)
		}
	}
	return is
}

// best is the first route of the lane, in the order of docs/trace.md 5.5,
// that shows the problem. It keeps the best route to each step for either
// answer of mark, and makes routes longer until none gets better.
func (m *model) best(lane int, shows, mark func([]int) bool) []RouteStep {
	type key struct {
		step int
		mark bool
	}
	best := map[key][]int{}
	backs := func(r []int) int {
		n := 0
		for i := 1; i < len(r); i++ {
			if m.back[r[i-1]][r[i]] {
				n++
			}
		}
		return n
	}
	better := func(a, b []int) bool {
		if x, y := backs(a), backs(b); x != y {
			return x < y
		}
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		return slices.Compare(a, b) < 0
	}
	try := func(r []int) bool {
		k := key{r[len(r)-1], mark(r)}
		if old, had := best[k]; had && !better(r, old) {
			return false
		}
		best[k] = r
		return true
	}
	for i := range m.t.Steps {
		if m.lane(i) == lane && !m.set(func(p int) bool { return m.next[p][i] }).some() {
			try([]int{i})
		}
	}
	flow := m.next.or(m.back)
	for more := true; more; {
		more = false
		for k, r := range best {
			for to, is := range flow[k.step] {
				if is && try(append(slices.Clone(r), to)) {
					more = true
				}
			}
		}
	}
	var first []int
	for _, r := range best {
		if shows(r) && (first == nil || better(r, first)) {
			first = r
		}
	}
	var out []RouteStep
	for i, p := range first {
		by := ""
		if i > 0 {
			by = "next"
			if m.back[first[i-1]][p] {
				by = "back"
			}
		}
		out = append(out, RouteStep{m.t.Steps[p].ID, by})
	}
	return out
}

// assumed says whether a live step of lane l requires c and no step of it,
// removed or not, ensures it.
func (m *model) assumed(l int, c string) bool {
	in := func(s set, names func(Step) []string) bool {
		return m.set(func(i int) bool {
			return s[i] && m.lane(i) == l && slices.Contains(names(m.t.Steps[i]), c)
		}).some()
	}
	all := m.set(func(int) bool { return true })
	return in(m.live, func(s Step) []string { return s.Requires }) && !in(all, func(s Step) []string { return s.Ensures })
}

func not(s set) set {
	out := make(set, len(s))
	for i := range s {
		out[i] = !s[i]
	}
	return out
}

func unique(xs []string) []string {
	var out []string
	for _, x := range xs {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}
