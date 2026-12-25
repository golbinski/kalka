package blueprint

import "slices"

// Steps around a step (docs/what-if.md): which live steps a route leads to
// or comes from, and what a step realizes further up.

// Later are the live steps a route along next and back leads to from the
// step, in block order. A loop can lead back to the step itself.
func (t *Trace) Later(id string) []string {
	return t.along(id, func(n *TraceNode) []string {
		var out []string
		for _, e := range slices.Concat(n.Next, n.Back) {
			out = append(out, e.To)
		}
		return out
	})
}

// Without are the live steps such a route leads to before a live step ensures
// the condition again, that step included: those that find it ended by the
// step.
func (t *Trace) Without(id, condition string) []string {
	return t.along(id, func(n *TraceNode) []string {
		if n.Live() && slices.Contains(n.Ensures, condition) {
			return nil
		}
		var out []string
		for _, e := range slices.Concat(n.Next, n.Back) {
			out = append(out, e.To)
		}
		return out
	})
}

// Earlier are the live steps from which such a route leads to the step.
func (t *Trace) Earlier(id string) []string {
	preds := predecessors(t)
	return t.along(id, func(n *TraceNode) []string { return preds[n.ID] })
}

func (t *Trace) along(id string, adjacent func(*TraceNode) []string) []string {
	if t.Node(id) == nil {
		return nil
	}
	adj := map[string][]string{}
	for i := range t.Nodes {
		adj[t.Nodes[i].ID] = adjacent(&t.Nodes[i])
	}
	return t.live(walk(adj[id], adj, func(string) bool { return false }))
}

// Above are the live steps reached from the step by following realizes
// upwards, in block order.
func (t *Trace) Above(id string) []string {
	if t.Node(id) == nil {
		return nil
	}
	return t.live(newGraph(t).closure(id, true))
}

func (t *Trace) live(in map[string]bool) []string {
	var out []string
	for _, n := range t.Nodes {
		if in[n.ID] && n.Live() {
			out = append(out, n.ID)
		}
	}
	return out
}

// Realized reports whether a live step realizes the step.
func (t *Trace) Realized(id string) bool {
	return slices.ContainsFunc(t.Nodes, func(n TraceNode) bool { return n.Live() && slices.Contains(n.Realizes, id) })
}
