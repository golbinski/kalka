package core

// The issues of documents, as the reader's plugins know them (spec 10.5).

import (
	"sort"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/resolve"
)

// IssuesView answers GET /api/issues: what the installed plugins make
// possible and what is known about the issues of a scope's documents.
type IssuesView struct {
	Caps   resolve.IssueCapsSummary     `json:"caps"`
	Issues map[string]resolve.IssueView `json:"issues"`
}

// IssuesIn looks up the issues the scope's documents name. The answer
// never waits for a plugin; an "issues" event says when more is known.
func (d *Node) IssuesIn(sc Scope) IssuesView {
	notify := func() { d.bus.Publish(BusEvent{Type: "issues"}) }
	var refs []bp.IssueRef
	seen := map[string]bool{}
	for _, in := range d.Store.List() {
		if in.Issue == "" || seen[in.Issue] || !d.Holds(sc, in.Path) {
			continue
		}
		if r, ok := bp.ParseIssue(in.Issue); ok {
			seen[in.Issue] = true
			refs = append(refs, r)
		}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].String() < refs[j].String() })
	return IssuesView{Caps: d.issues.Summary(notify), Issues: d.issues.Lookup(refs, notify)}
}

// GraphIssues is what the reader's plugins know about the issues of a
// graph's cards: the tracker status the canvas shows on a card (spec
// 11.1). It is an overlay of the API only, from the reader's cache, so
// kalka graph stays the same with and without one; kalka never reads
// anything into the status.
func (d *Node) GraphIssues(g check.Graph) map[string]resolve.IssueView {
	var refs []bp.IssueRef
	seen := map[string]bool{}
	for _, n := range g.Nodes {
		if n.Card != "" || n.Issue == "" || seen[n.Issue] {
			continue
		}
		if r, ok := bp.ParseIssue(n.Issue); ok {
			seen[n.Issue] = true
			refs = append(refs, r)
		}
	}
	if len(refs) == 0 {
		return map[string]resolve.IssueView{}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].String() < refs[j].String() })
	return d.issues.Lookup(refs, func() { d.bus.Publish(BusEvent{Type: "issues"}) })
}

// issueView is the open document's issue, or nil.
func (d *Node) issueView(doc *bp.Document, rel string) *resolve.IssueView {
	r, ok := doc.Issue()
	if !ok {
		return nil
	}
	v := d.issues.Lookup([]bp.IssueRef{r}, func() {
		d.bus.Publish(BusEvent{Type: "issues", Data: map[string]string{"path": rel}})
	})[r.String()]
	return &v
}

// PluginChanged is called after the scheme's plugin settings changed (or
// may have): what was fetched with the old ones is dropped, not marked
// stale, and the page is told once each to ask again (spec 10.6).
func (d *Node) PluginChanged(scheme string) {
	if d.opts.Plugins != nil {
		d.opts.Plugins.Forget(scheme)
	}
	d.refs.ForgetScheme(scheme)
	d.issues.ForgetScheme(scheme)
	for _, t := range []string{"issues", "refs", "plugins"} {
		d.bus.Publish(BusEvent{Type: t, Data: map[string]string{"scheme": scheme}})
	}
}
