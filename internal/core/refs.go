package core

import (
	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/resolve"
)

// TraceView is a trace block with the divergences that depend on the
// reader's plugins added: Unresolved and Stale (spec 6.10).
type TraceView struct {
	bp.Trace
	// Divergences are the graph's and the reader's, [] when there are none:
	// the page reads the list of every trace.
	Divergences []bp.Divergence `json:"divergences"`
	// Graph counts the divergences computed from the graph alone; the rest
	// of Divergences are Unresolved and Stale.
	Graph int `json:"graph"`
}

// refViews resolves the blueprint's references and builds the trace views.
// graph are the graph divergences by trace index (check.Result), nil when
// only the reader's are wanted. done runs when background resolution has
// more to show.
func (d *Node) refViews(doc *bp.Document, graph [][]bp.Divergence, done func()) ([]TraceView, map[string]resolve.RefView) {
	refs := d.refs.Lookup(doc, doc.References(), done)
	traces := doc.Traces()
	out := make([]TraceView, 0, len(traces))
	for i, t := range traces {
		divs := t.Divergences
		if graph != nil {
			divs = graph[i]
		}
		tv := TraceView{Trace: t, Graph: len(divs)}
		tv.Divergences = append([]bp.Divergence(nil), divs...)
		if t.Valid() {
			last := t.Lanes[len(t.Lanes)-1]
			for _, n := range t.Nodes {
				// Removed steps take no part; a new step need not have code
				// to point at yet.
				if !n.Live() {
					continue
				}
				r, has := refs[n.Ref]
				if !has && n.Ref != "" {
					r = resolve.RefView{Ref: n.Ref}
					r.Error = "not a plugin reference"
				}
				switch {
				case n.Change == bp.ChangeNew:
				case n.Lane == last && n.Ref == "" && len(t.Lanes) > 1:
					// With one lane there is nothing to compare: the
					// trace is a process told once, code or not.
					tv.Divergences = append(tv.Divergences, bp.Divergence{Class: bp.DivUnresolved, Node: n.ID, Detail: "no reference"})
				case n.Ref != "" && !r.OK:
					tv.Divergences = append(tv.Divergences, bp.Divergence{Class: bp.DivUnresolved, Node: n.ID, Detail: r.Error})
				}
				if r.OK && len(r.Warnings) > 0 {
					tv.Divergences = append(tv.Divergences, bp.Divergence{Class: bp.DivStale, Node: n.ID, Detail: r.Warnings[0].Text})
				}
			}
		}
		if tv.Divergences == nil {
			tv.Divergences = []bp.Divergence{}
		}
		out = append(out, tv)
	}
	// Trace refs that are not plugin refs (an https link) still get a view.
	for _, t := range traces {
		for _, n := range t.Nodes {
			if _, ok := refs[n.Ref]; n.Ref != "" && !ok {
				v := resolve.RefView{Ref: n.Ref}
				v.Error = "not a plugin reference"
				refs[n.Ref] = v
			}
		}
	}
	return out, refs
}
