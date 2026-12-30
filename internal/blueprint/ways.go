package blueprint

import (
	"cmp"
	"slices"
)

// Ways are routes through the first lane that together use each of its next
// and back edges at least once: what `kalka tests` lists (docs/tests.md 2).
// They are few, not every combination, and the same on every machine. Routes
// through removed steps count.
func (t *Trace) Ways() [][]RouteStep {
	if len(t.Lanes) == 0 {
		return nil
	}
	pos := map[string]int{}
	var steps []*TraceNode
	for i := range t.Nodes {
		if n := &t.Nodes[i]; n.Lane == t.Lanes[0] {
			pos[n.ID] = len(steps)
			steps = append(steps, n)
		}
	}
	type edge struct {
		from, to int
		by       string
	}
	next, prev, back := make([][]int, len(steps)), make([][]int, len(steps)), make([][]int, len(steps))
	var edges []edge
	for i, n := range steps {
		for _, e := range n.Next {
			if to := pos[e.To]; !slices.Contains(next[i], to) {
				next[i], prev[to] = append(next[i], to), append(prev[to], i)
				edges = append(edges, edge{i, to, "next"})
			}
		}
		for _, e := range n.Back {
			if to := pos[e.To]; !slices.Contains(back[i], to) {
				back[i] = append(back[i], to)
				edges = append(edges, edge{i, to, "back"})
			}
		}
	}
	// far is how many next edges each step is away from the nearest of
	// these, or -1, counted against the direction of adj.
	far := func(of []int, adj [][]int) []int {
		d := make([]int, len(steps))
		for i := range d {
			d[i] = -1
		}
		for _, x := range of {
			d[x] = 0
		}
		for open := of; len(open) > 0; open = open[1:] {
			for _, y := range adj[open[0]] {
				if d[y] < 0 {
					d[y], open = d[open[0]]+1, append(open, y)
				}
			}
		}
		return d
	}
	// down follows next from a step to the nearest of what d counts to. Of
	// two ways as long, it takes the step that comes first in the block.
	down := func(from int, d []int) []edge {
		var out []edge
		for d[from] > 0 {
			to := -1
			for _, y := range next[from] {
				if d[y] == d[from]-1 && (to < 0 || y < to) {
					to = y
				}
			}
			out, from = append(out, edge{from, to, "next"}), to
		}
		return out
	}
	var starts, ends, loops []int
	for i := range steps {
		if len(prev[i]) == 0 {
			starts = append(starts, i)
		}
		switch {
		case len(back[i]) > 0:
			loops = append(loops, i)
		case len(next[i]) == 0:
			ends = append(ends, i)
		}
	}
	toEnd, toLoop := far(ends, prev), far(loops, prev)
	type way struct {
		start int
		edges []edge
	}
	var ways []way
	used := map[edge]int{}
	for _, e := range edges {
		if used[e] > 0 {
			continue
		}
		to := far([]int{e.from}, prev)
		w := way{start: -1}
		for _, s := range starts {
			if to[s] >= 0 && (w.start < 0 || to[s] < to[w.start]) {
				w.start = s
			}
		}
		w.edges = append(down(w.start, to), e)
		switch {
		case e.by == "back":
		case toEnd[e.to] >= 0:
			w.edges = append(w.edges, down(e.to, toEnd)...)
		default:
			w.edges = append(w.edges, down(e.to, toLoop)...)
			last := w.edges[len(w.edges)-1].to
			w.edges = append(w.edges, edge{last, back[last][0], "back"})
		}
		for _, x := range w.edges {
			used[x]++
		}
		ways = append(ways, w)
	}
	ways = slices.DeleteFunc(ways, func(w way) bool {
		if slices.ContainsFunc(w.edges, func(e edge) bool { return used[e] == 1 }) {
			return false
		}
		for _, e := range w.edges {
			used[e]--
		}
		return true
	})
	for _, s := range starts {
		if len(next[s])+len(back[s]) == 0 {
			ways = append(ways, way{start: s})
		}
	}
	slices.SortStableFunc(ways, func(a, b way) int { return cmp.Compare(a.start, b.start) })
	var out [][]RouteStep
	for _, w := range ways {
		route := []RouteStep{{Step: steps[w.start].ID}}
		for _, e := range w.edges {
			route = append(route, RouteStep{steps[e.to].ID, e.by})
		}
		if slices.ContainsFunc(route, func(s RouteStep) bool { return t.Node(s.Step).Live() }) {
			out = append(out, route)
		}
	}
	return out
}

// Below are the steps that realize the step, directly or through others, in
// block order. Removed ones are among them, and lead on.
func (t *Trace) Below(id string) []*TraceNode {
	adj := map[string][]string{}
	for _, n := range t.Nodes {
		for _, m := range n.Realizes {
			adj[m] = append(adj[m], n.ID)
		}
	}
	in := walk(adj[id], adj, func(string) bool { return false })
	var out []*TraceNode
	for i := range t.Nodes {
		if in[t.Nodes[i].ID] {
			out = append(out, &t.Nodes[i])
		}
	}
	return out
}
