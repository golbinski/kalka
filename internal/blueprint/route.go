package blueprint

import (
	"cmp"
	"slices"
	"strings"
)

// RouteStep is a step on a route through a lane, and the keyword of the
// edge that leads to it from the step before: next, back, or none for the
// first.
type RouteStep struct {
	Step string `json:"step"`
	By   string `json:"by,omitempty"`
}

// RouteText is a route in one line: H1 → H2 → back H1.
func RouteText(route []RouteStep) string {
	var b strings.Builder
	for i, s := range route {
		if i > 0 {
			b.WriteString(" → ")
		}
		if s.By == "back" {
			b.WriteString("back ")
		}
		b.WriteString(s.Step)
	}
	return b.String()
}

// place is a step of a route with a condition true or not on arrival.
type place struct {
	at   int
	hold bool
}

// path is a route being looked for: the places it passes, the last being
// where it is.
type path struct {
	places []place
	by     []string
	backs  int
}

// before orders routes: the fewest back edges, then the fewest steps, then
// the one whose step comes first in the block where they part
// (docs/trace.md 5.5).
func (p path) before(q path) int {
	return cmp.Or(
		cmp.Compare(p.backs, q.backs),
		cmp.Compare(len(p.places), len(q.places)),
		slices.CompareFunc(p.places, q.places, func(a, b place) int { return cmp.Compare(a.at, b.at) }),
	)
}

// firstRoute is the first route, in the order of before, from one of the
// given places to one that found says yes to. after gives what holds when a
// place is left, and no when no route may pass it. Every longer route comes
// after its beginning, so the first to arrive at a place is the best there.
func (g *graph) firstRoute(from []place, after func(place) (hold, ok bool), found func(place) bool) []RouteStep {
	var open []path
	for _, p := range from {
		open = append(open, path{places: []place{p}, by: []string{""}})
	}
	seen := map[place]bool{}
	for len(open) > 0 {
		first := 0
		for i := range open {
			if open[i].before(open[first]) < 0 {
				first = i
			}
		}
		p := open[first]
		open = slices.Delete(open, first, first+1)
		last := p.places[len(p.places)-1]
		if seen[last] {
			continue
		}
		seen[last] = true
		hold, ok := after(last)
		if !ok {
			continue
		}
		if found(last) {
			var out []RouteStep
			for i, x := range p.places {
				out = append(out, RouteStep{g.t.Nodes[x.at].ID, p.by[i]})
			}
			return out
		}
		n := &g.t.Nodes[last.at]
		for _, e := range slices.Concat(n.Next, n.Back) {
			by, backs := "next", p.backs
			if !slices.Contains(n.Next, e) {
				by, backs = "back", backs+1
			}
			to := place{g.pos[e.To], hold}
			if !seen[to] {
				open = append(open, path{append(slices.Clone(p.places), to), append(slices.Clone(p.by), by), backs})
			}
		}
	}
	return nil
}

// routeWithout is a route from a start of s's lane to s on which c does not
// hold when s is reached.
func (g *graph) routeWithout(s *TraceNode, c string, start map[string]bool, assumed bool) []RouteStep {
	var from []place
	for i, n := range g.t.Nodes {
		if n.Lane == s.Lane && start[n.ID] {
			from = append(from, place{i, assumed})
		}
	}
	return g.firstRoute(from, func(p place) (bool, bool) {
		n := &g.t.Nodes[p.at]
		switch {
		case !n.Live():
			return p.hold, true
		case slices.Contains(n.Ensures, c):
			return true, true
		}
		return p.hold && !slices.Contains(n.Ends, c), true
	}, func(p place) bool { return !p.hold && g.t.Nodes[p.at].ID == s.ID })
}

// routePast is a route of the first lane from a start to an end that passes
// no live step that realizes goal.
func (g *graph) routePast(goal string, start map[string]bool) []RouteStep {
	var from []place
	for i, n := range g.t.Nodes {
		if g.lane(n.ID) == 0 && start[n.ID] {
			from = append(from, place{at: i})
		}
	}
	return g.firstRoute(from, func(p place) (bool, bool) {
		n := &g.t.Nodes[p.at]
		return false, !n.Live() || !slices.Contains(n.Goals, goal)
	}, func(p place) bool { return len(g.t.Nodes[p.at].Next) == 0 })
}
