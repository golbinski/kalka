package check

import (
	"fmt"
	"slices"
	"sort"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// Row is one line of the invariants matrix (spec 11.1, 12.4): one of the
// document's own invariants, or another document's invariant one of its
// trace steps guards.
type Row struct {
	// Ref is the id, or <domain>#<id> for a domain invariant.
	Ref       string `json:"ref"`
	ID        string `json:"id"`
	Domain    string `json:"domain,omitempty"`
	Statement string `json:"statement,omitempty"`
	Why       string `json:"why,omitempty"`
	// Kind is what a blueprint's invariant is for the domain: local, new
	// or changed (docs/language.md); For the domain node its block is for.
	Kind string `json:"kind,omitempty"`
	For  string `json:"for,omitempty"`
	// Was is, for a changed one, the text the domain node has, and Also the
	// names it has there: guards may use them too.
	Was  string   `json:"was,omitempty"`
	Also []string `json:"also,omitempty"`
	// By is the title of the plan node above that changes a domain
	// invariant: Statement is its text, Was the domain's.
	By string `json:"by,omitempty"`
	// Section is the heading the invariant is under: its anchor is
	// §<section>#<id>. Empty for a domain invariant.
	Section string `json:"section,omitempty"`
	Line    int    `json:"line"`
	// Resolved is false for a domain invariant whose version is not here
	// or that the version does not have.
	Resolved bool `json:"resolved"`
	// GuardedBy are the document's own steps, and those of other plans
	// (Guards.AddGuards).
	GuardedBy []Guard `json:"guarded_by"`
	// GuardedWhenBuiltBy are the steps of implemented plans that guard it:
	// true when the plan was built, and not known since.
	GuardedWhenBuiltBy []Guard `json:"guarded_when_built_by,omitempty"`
	// Gaps name what the checks found missing: unguarded.
	Gaps []string `json:"gaps"`
	// Standing is, for a domain's invariant, which plans brought it and
	// whether the code keeps it yet (AddStanding).
	Standing
}

// AddStanding puts the standing of domain items into the rows of doc: its own
// when it is a domain, as at version at (0 as it stands), else those it names.
func (s *Standings) AddStanding(rows []Row, doc *bp.Document, c DomainContext, at int64) {
	for i, r := range rows {
		switch {
		case r.Domain == "" && doc.IsDomain():
			rows[i].Standing = s.Of(doc, r.ID, at)
			if at == 0 {
				rows[i].WouldBe = s.WouldBe(doc, r.ID, "", Held{})
			}
		case r.Domain != "" && r.Domain != bp.ParentRef && r.Resolved:
			ref, _ := bp.ParseInvRef(r.Ref)
			if n, _ := c.Lookup(ref.Team, ref.Domain); n != nil {
				rows[i].Standing = s.Of(n, r.ID, n.DomainVersion())
				if !doc.IsDomain() {
					rows[i].WouldBe = s.WouldBe(n, r.ID, r.Statement, Held{Doc: doc, Docs: s.docs})
				}
			}
		}
	}
}

// Matrix is the invariants matrix of doc, read against the domain paths
// of Result.Context.
func Matrix(doc *bp.Document, c DomainContext, docs Docs) []Row {
	rows := []Row{}
	for _, v := range doc.Invariants() {
		r := Row{Ref: v.ID, ID: v.ID, Statement: v.Statement, Why: v.Why, For: v.For, Section: v.Section, Line: v.Line, Resolved: true}
		if !doc.IsDomain() {
			r.Kind = ItemKind(v, c)
			if r.Kind == bp.ItemChanged {
				node, _ := c.LookupNode(v.For)
				r.Was = nodeInvariant(node, v.ID).Statement
				r.Also = c.namesOf(v)
			}
		}
		r.GuardedBy = ownGuards(doc, v.ID)
		if doc.TracesRead() && !slices.ContainsFunc(r.GuardedBy, func(n Guard) bool { return !n.Removed }) {
			r.Gaps = append(r.Gaps, "unguarded")
		}
		rows = append(rows, r.norm())
	}
	for _, a := range doc.DomainRefs() {
		if v := doc.ItemFor(a.Ref); v != nil && ItemKind(*v, c) == bp.ItemChanged {
			continue // the plan's own row, by the domain's name for it
		}
		r := Row{Ref: a.Text, ID: a.Ref.ID, Domain: a.Ref.Domain, Line: a.Line}
		if dom, _ := c.Lookup(a.Ref.Team, a.Ref.Domain); dom != nil {
			if v := dom.Invariant(a.Ref.ID); v != nil {
				r.Resolved = true
				r.Statement, r.Why = v.Statement, v.Why
				if up, by := c.changedAbove(a.Ref); up != nil {
					r.Statement, r.Why, r.Was, r.By = up.Statement, up.Why, v.Statement, by.Title()
				}
			}
		}
		r.GuardedBy = ownGuards(doc, a.Text)
		rows = append(rows, r.norm())
	}
	// Invariants inherited from the plan nodes above, named parent#<id>.
	path, _, cycle := PlanPath(doc, docs)
	for _, a := range doc.ParentRefs() {
		r := Row{Ref: a.Text, ID: a.Ref.ID, Domain: bp.ParentRef, Line: a.Line}
		if !cycle {
			for i := len(path) - 1; i >= 0 && !r.Resolved; i-- {
				if v := path[i].Invariant(a.Ref.ID); v != nil {
					r.Resolved = true
					r.Statement, r.Why = v.Statement, v.Why
				}
			}
		}
		r.GuardedBy = ownGuards(doc, a.Text)
		rows = append(rows, r.norm())
	}
	return rows
}

func (r Row) norm() Row {
	if r.GuardedBy == nil {
		r.GuardedBy = []Guard{}
	}
	if r.Gaps == nil {
		r.Gaps = []string{}
	}
	return r
}

// ownGuards are the steps of doc itself that guard an invariant.
func ownGuards(doc *bp.Document, ref string) []Guard {
	var out []Guard
	for _, n := range doc.GuardedBy(ref) {
		g := Guard{TraceRefNode: n}
		for _, t := range doc.Traces() {
			if s := t.Node(n.Node); t.Index == n.Trace && s != nil {
				g.Text = s.Text
			}
		}
		out = append(out, g)
	}
	return out
}

// otherTeam says that ref names another team's domain than dom.
func otherTeam(ref bp.InvRef, dom *bp.Document) bool {
	return ref.Team != "" && dom.Team() != "" && ref.Team != dom.Team()
}

// Affected is one held blueprint a domain release would concern.
type Affected struct {
	Path     string       `json:"path"`
	Title    string       `json:"title"`
	Problems []bp.Problem `json:"problems"`
}

// Impact is what releasing dom's current text would mean for held blueprints
// of the same domain (spec 6.12, 11.1): invariant-gone-in-newer for an
// invariant they reference that the text no longer has, alias-in-new-version
// for an alias the text introduces that they use. ds gives each blueprint's
// referenced version, to tell new aliases from old ones.
func Impact(dom *bp.Document, blueprints map[string]*bp.Document, ds Domains) []Affected {
	name := dom.DomainName()
	out := []Affected{}
	if name == "" {
		return out
	}
	m := bp.NewMatcher(dom.Glossary())
	next := dom.DomainVersion() + 1
	for _, path := range sortedPaths(blueprints) {
		doc := blueprints[path]
		var ref bp.DomainRef
		for _, r := range doc.DomainRefsNamed() {
			if r.Domain == name && (dom.Team() == "" || r.Team == dom.Team()) {
				ref = r
			}
		}
		if ref.Domain == "" || doc.IsDomain() {
			continue
		}
		var ps []bp.Problem
		for _, a := range doc.DomainRefs() {
			if a.Ref.Domain == name && !otherTeam(a.Ref, dom) && dom.Invariant(a.Ref.ID) == nil {
				ps = append(ps, bp.NewProblem(rules.InvariantGoneInNewer, 0, fmt.Sprintf("references %s, which v%d no longer has", a.Text, next)))
			}
		}
		var old map[string]bool // phrases that are aliases in the version it references
		if ds != nil {
			if v := ds.Version(ref.Team, ref.Domain, ref.Version); v != nil {
				old = map[string]bool{}
				for _, t := range v.Glossary() {
					for _, a := range t.Aliases {
						old[bp.PhraseKey(a)] = true
					}
				}
			}
		}
		seen := map[string]bool{}
		for _, u := range doc.TermUses(m) {
			k := bp.PhraseKey(u.Surface)
			if !u.Alias || old[k] || seen[k] {
				continue
			}
			seen[k] = true
			ps = append(ps, bp.NewProblem(rules.AliasInNewVersion, 0, fmt.Sprintf("uses %q, which v%d makes an alias of %q", u.Surface, next, m.Terms()[u.Term].Term)))
		}
		if len(ps) > 0 {
			out = append(out, Affected{Path: path, Title: doc.Title(), Problems: ps})
		}
	}
	return out
}

func sortedPaths(m map[string]*bp.Document) []string {
	ps := make([]string, 0, len(m))
	for p := range m {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}
