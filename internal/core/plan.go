package core

// The plan graph in the document view (spec 6.18): breadcrumbs from the
// root plan node, the goal tree with computed states, and the children.

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

// Crumb is one plan node on the way to a document, or one of its children.
type Crumb struct {
	KalkaID string `json:"kalka_id"`
	Rel     string `json:"rel,omitempty"`
	Title   string `json:"title"`
	Issue   string `json:"issue,omitempty"`
}

// PlanView is the document's place in the plan graph.
type PlanView struct {
	// Path runs from the root plan node to the parent; Missing is the id of
	// a parent not held here, Cycle set when kalka_parent leads back.
	Path    []Crumb `json:"path"`
	Missing string  `json:"missing,omitempty"`
	Cycle   bool    `json:"cycle,omitempty"`
	// Goals is the goal tree with computed states; Children the documents
	// naming this one as their parent.
	Goals    []check.GoalNode `json:"goals"`
	Children []Crumb          `json:"children"`
	// Moved are children that moved to teams not held here. A child made
	// in such a team is not known here at all.
	Moved []MovedChildren `json:"moved,omitempty"`
}

// MovedChildren counts the children that moved to one team not held here.
type MovedChildren struct {
	Team  string `json:"team"`
	Count int    `json:"count"`
}

// movedChildren are the children of the plan node id that moved to teams
// not held here: their tombstones keep the parent, and where they went.
func (r *reading) movedChildren(id string) []MovedChildren {
	held := map[string]bool{}
	for _, t := range r.teamDirs() {
		held[t.Name] = true
	}
	count := map[string]int{}
	for _, t := range r.teamDirs() {
		stubs, _ := filepath.Glob(filepath.Join(t.Dir, ".kalka", "tombstones", "*.md"))
		for _, p := range stubs {
			doc, err := r.d.Store.ReadTech(p)
			if err != nil || !strings.EqualFold(doc.PlanParent(), id) {
				continue
			}
			if to, _, ok := strings.Cut(doc.MovedTo(), "/"); ok && !held[to] {
				count[to]++
			}
		}
	}
	var out []MovedChildren
	for _, team := range slices.Sorted(maps.Keys(count)) {
		out = append(out, MovedChildren{Team: team, Count: count[team]})
	}
	return out
}

// storeDocs serves the plan graph to the checker from the documents held
// here, in one scope (spec 14): a parent is looked up there first, then
// anywhere (a Personal draft may sit under a team epic), but children only
// count in the scope, so a draft does not change a team plan's states.
// A copy's former id (kalka_from) is not followed.
type storeDocs struct {
	r     *reading
	scope string
}

// File implements check.Filer.
func (s storeDocs) File(doc *bp.Document) string { return s.r.rels[doc] }

// docsAt is the plan graph seen from the document at path, read once.
func (d *Node) docsAt(path string) storeDocs { return d.reading().docsAt(path) }

func (s storeDocs) ByID(id string) *bp.Document {
	var here, elsewhere []string
	for _, in := range s.r.all() {
		if !strings.EqualFold(in.KalkaID, id) || in.ParseError != "" {
			continue
		}
		if in.Scope == s.scope {
			if in.Duplicate {
				return nil
			}
			here = append(here, in.Path)
		} else {
			elsewhere = append(elsewhere, in.Path)
		}
	}
	paths := here
	if len(paths) == 0 {
		paths = elsewhere
	}
	if len(paths) != 1 {
		return nil
	}
	f := s.r.file(paths[0])
	if f == nil {
		return nil
	}
	doc := s.r.released(f)
	s.r.rels[doc] = s.r.d.rel(f.Path)
	return doc
}

func (s storeDocs) Children(id string) []*bp.Document {
	var out []*bp.Document
	for _, in := range s.r.all() {
		// Children count in the scope, and in every held team when the
		// scope is a team: a plan tree may span teams. A Personal draft
		// never changes a team plan's states.
		same := in.Scope == s.scope || (in.Scope != "" && s.scope != "")
		if !strings.EqualFold(in.Parent, id) || !same || in.Duplicate || in.ParseError != "" {
			continue
		}
		if f := s.r.file(in.Path); f != nil {
			doc := s.r.released(f)
			s.r.rels[doc] = in.Rel
			out = append(out, doc)
		}
	}
	return out
}

// EveryPlan implements check.EveryPlan: what is held is always read.
func (s storeDocs) EveryPlan() ([]check.Held, bool) {
	var out []check.Held
	for _, in := range s.r.all() {
		if in.Domain != "" || in.ParseError != "" || in.Duplicate || in.Archived || !in.Kalka {
			continue
		}
		f := s.r.file(in.Path)
		if f == nil || f.Doc.IsDomain() {
			continue
		}
		// The list may be a moment behind the file.
		if _, archived := f.Doc.Archived(); !archived {
			out = append(out, check.Held{Doc: s.r.released(f), File: in.Rel, Docs: s.r.docsAt(f.Path)})
		}
	}
	return out, true
}

func (r *reading) crumb(doc *bp.Document) Crumb {
	c := Crumb{KalkaID: doc.KalkaID(), Title: doc.Title()}
	if r, ok := doc.Issue(); ok {
		c.Issue = r.String()
	}
	for _, in := range r.all() {
		if in.KalkaID != "" && strings.EqualFold(in.KalkaID, doc.KalkaID()) && !in.Duplicate {
			c.Rel = in.Rel
			break
		}
	}
	return c
}

// planView is the plan graph around doc, nil for a document outside it:
// no parent, no goals and no children.
func (r *reading) planView(at string, doc *bp.Document) *PlanView {
	docs := r.docsAt(at)
	var kids []*bp.Document
	var moved []MovedChildren
	if id := doc.KalkaID(); id != "" {
		kids, moved = docs.Children(id), r.movedChildren(id)
	}
	if doc.PlanParent() == "" && len(doc.Goals()) == 0 && len(kids) == 0 && len(moved) == 0 {
		return nil
	}
	v := &PlanView{Path: []Crumb{}, Children: []Crumb{}, Moved: moved}
	path, missing, cycle := check.PlanPath(doc, docs)
	for _, p := range path {
		v.Path = append(v.Path, r.crumb(p))
	}
	v.Missing, v.Cycle = missing, cycle
	v.Goals = check.GoalTree(doc, docs)
	for _, k := range kids {
		c := r.crumb(k)
		c.Rel = docs.File(k)
		v.Children = append(v.Children, c)
	}
	return v
}

// AgentContext is the agent context of the document at path (spec 6.18),
// focused or full.
func (d *Node) AgentContext(path string, full bool) (check.AgentContext, error) {
	f, err := d.Store.Load(d.resolve(path))
	if err != nil {
		return check.AgentContext{}, err
	}
	r := d.reading()
	return check.Context(d.rel(f.Path), f.Doc, check.Options{Domains: r.domains(), Docs: r.docsAt(f.Path), Approval: d.approvalOf}, full), nil
}

// WhatIf is the list of what-if questions of the document at path
// (docs/what-if.md).
func (d *Node) WhatIf(path string) (check.WhatIfList, error) {
	f, err := d.Store.Load(d.resolve(path))
	if err != nil {
		return check.WhatIfList{}, err
	}
	return check.WhatIf(f.Doc, d.reading().options(f.Path), "")
}
