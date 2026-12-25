package check

// The contract checks that need the knowledge path (docs/trace.md 5.5): a
// step that changes a term and does not guard an invariant mentioning it
// (unguarded-change), and a changes value that names no term
// (changes-unknown-term). The other contract classes need only the block and
// come with the trace.

import (
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// Divergences are the graph divergences of each of doc's trace blocks, by
// trace index: those the block gives, and unguarded-change. The knowledge
// path is read only when a step has changes.
func Divergences(doc *bp.Document, o Options) [][]bp.Divergence {
	if !usesChanges(doc) {
		return contractsIn(doc, DomainContext{}, Glossary{}, nil).divs
	}
	c := domainContext(doc, o.Domains, o.Docs)
	return contractsIn(doc, c, GlossaryOf(doc, c), o.Docs).divs
}

// contracts is what the knowledge path says about doc's traces; divs are by
// trace index.
type contracts struct {
	divs     [][]bp.Divergence
	problems []bp.Problem
	// looked is set when a step has changes and the whole knowledge path is
	// here, so that the invariants that mention a term could be looked for;
	// atRisk are then those of unguarded-change, by trace index, in the
	// order of the steps.
	looked bool
	atRisk [][]atRisk
}

// atRisk is an invariant that mentions what a step changes and that the
// step does not guard: one unguarded-change, with the changes values that
// name the terms.
type atRisk struct {
	node, ref, statement string
	values               []string
}

// pathInvariant is an invariant a step's guards can name.
type pathInvariant struct {
	ref, statement string
	// words are the domain nodes whose words the statement is in, as
	// Term.Domain writes them; none for the plan's own.
	words []string
	// keys are the ways guards can name it, each counting.
	keys []string
	// item is the domain node's invariant this one is, "<node key>#<id>",
	// so that a plan's text of it replaces the domain's; "" for a plan's.
	item string
	// changed: the statement is a plan's text of item.
	changed  bool
	mentions map[int]bool
}

func usesChanges(doc *bp.Document) bool {
	return slices.ContainsFunc(doc.Traces(), func(t bp.Trace) bool {
		return slices.ContainsFunc(t.Nodes, func(n bp.TraceNode) bool { return len(n.Changes) > 0 })
	})
}

// contractsIn is contracts of doc read against c and g. It judges nothing
// on partial knowledge: with a document of the path not here, a term or an
// invariant could be missing.
func contractsIn(doc *bp.Document, c DomainContext, g Glossary, docs Docs) contracts {
	traces := doc.Traces()
	out := contracts{divs: make([][]bp.Divergence, len(traces)), atRisk: make([][]atRisk, len(traces))}
	for i := range traces {
		out.divs[i] = traces[i].Divergences
	}
	if !usesChanges(doc) || !c.Complete() || g.State == GlossaryNotKept {
		return out
	}
	path, missing, cycle := PlanPath(doc, docs)
	if missing != "" || cycle {
		return out
	}
	out.looked = true
	invs := pathInvariants(doc, c, path)
	m := bp.NewMatcher(g.Terms)
	for i := range invs {
		invs[i].mentions = mentioned(m, invs[i].statement, invs[i].words)
	}
	for i := range traces {
		t := &traces[i]
		if !t.Valid() {
			continue
		}
		var add []bp.Divergence
		for _, s := range t.Nodes {
			var changed []int
			named := make([][]int, len(s.Changes)) // the terms each value names
			for at, v := range s.Changes {
				hits := resolveTerm(c, g.Terms, v)
				if len(hits) == 0 {
					p := bp.NewProblem(rules.ChangesUnknownTerm, s.Line, fmt.Sprintf("trace %d, step %s: %s", t.Index+1, s.ID, noTerm(v, len(g.Terms) > 0)))
					p.Node = s.ID
					out.problems = append(out.problems, p)
				}
				changed = append(changed, hits...)
				named[at] = hits
			}
			if !s.Live() || len(changed) == 0 {
				continue
			}
			for _, v := range invs {
				if slices.ContainsFunc(s.Guards, func(ref string) bool { return slices.Contains(v.keys, norm(ref)) }) {
					continue
				}
				var names []string
				for _, j := range changed {
					if v.mentions[j] && !slices.Contains(names, g.Terms[j].Term) {
						names = append(names, g.Terms[j].Term)
					}
				}
				if len(names) == 0 {
					continue
				}
				risk := atRisk{node: s.ID, ref: v.ref, statement: v.statement}
				for at, hits := range named {
					if slices.ContainsFunc(hits, func(j int) bool { return v.mentions[j] }) {
						risk.values = append(risk.values, s.Changes[at])
					}
				}
				out.atRisk[i] = append(out.atRisk[i], risk)
				add = append(add, bp.Divergence{Class: bp.DivUnguardedChange, Node: s.ID,
					Detail: fmt.Sprintf("%s (%s)", v.ref, strings.Join(names, ", ")), Names: append([]string{v.ref}, names...), Statement: v.statement})
			}
		}
		if len(add) > 0 {
			out.divs[i] = slices.Concat(t.Divergences, add)
			t.InFlowOrder(out.divs[i])
		}
	}
	return out
}

// noTerm is changes-unknown-term's message for a changes value that names no term.
func noTerm(v string, hasTerms bool) string {
	switch k := bp.PhraseKey(v); {
	case k == bp.ChangeNew || k == bp.ChangeModified || k == bp.ChangeRemoved:
		return fmt.Sprintf("changes %s names no term; did you mean change %s?", v, k)
	case !hasTerms:
		return fmt.Sprintf("changes %s: the document has no glossary; name the domain in kalka_parent, or define %s in a glossary block", v, v[strings.LastIndex(v, "#")+1:])
	}
	return fmt.Sprintf("changes %s names no term of the glossary; write a term it has (or a form or alias of one), or define %s in a glossary block", v, v[strings.LastIndex(v, "#")+1:])
}

// resolveTerm are the terms a changes value names, by the term, a form or
// an alias; domain# or team/domain# before the word picks one domain's.
func resolveTerm(c DomainContext, terms []bp.Term, v string) []int {
	node := ""
	if i := strings.LastIndex(v, "#"); i >= 0 {
		team, name, ok := bp.ParseNode(v[:i])
		if !ok || team != "" && c.nodes[key(team, name)] == nil {
			return nil
		}
		node, v = v[:i], v[i+1:]
	}
	k := bp.PhraseKey(v)
	var out []int
	for j, t := range terms {
		if (node == "" || t.From(node)) && namedBy(t, k) {
			out = append(out, j)
		}
	}
	return out
}

// namedBy reports whether the phrase key is the term, one of its forms or
// one of its aliases.
func namedBy(t bp.Term, k string) bool {
	is := func(p string) bool { return bp.PhraseKey(p) == k }
	return is(t.Term) || slices.ContainsFunc(t.Forms, is) || slices.ContainsFunc(t.Aliases, is)
}

// mentioned are the terms a statement mentions, by name or form. A word of
// several domains is, when nodes of words (root first) define it, the one of
// the last that does.
func mentioned(m *bp.Matcher, s string, words []string) map[int]bool {
	out := map[int]bool{}
	for _, mt := range m.Match(s) {
		q := bp.Qualifier(s, mt.Start)
		k := bp.PhraseKey(s[mt.Start:mt.End])
		var all []int
		near, at := -1, -1
		for j, t := range m.Terms() {
			t.Aliases = nil
			if q != "" && !t.From(q) || !namedBy(t, k) {
				continue
			}
			all = append(all, j)
			if w := slices.Index(words, t.Domain); w > at {
				near, at = j, w
			}
		}
		if near >= 0 {
			all = []int{near}
		}
		for _, j := range all {
			out[j] = true
		}
	}
	return out
}

// pathInvariants are the invariants guards can name, in the order they are
// reported: the document's own, those of the plan nodes above, nearest
// first, then the domain nodes', root first.
func pathInvariants(doc *bp.Document, c DomainContext, plan []*bp.Document) []pathInvariant {
	var out []pathInvariant
	at := map[string]int{} // domain item → its place in out
	// domainKeys are the ways guards name a domain node's invariant.
	domainKeys := func(team, name, id string) []string {
		keys := []string{team + "/" + name + "#" + id}
		if len(c.names[name]) <= 1 {
			keys = append(keys, name+"#"+id)
		}
		return keys
	}
	// add appends a plan's invariant; in a for block, one whose id the
	// node has is the node's, in the plan's words.
	add := func(v bp.Invariant, ref string, words []string) {
		in := pathInvariant{ref: ref, statement: v.Statement, words: words, keys: []string{ref}}
		if team, name, ok := bp.ParseNode(v.For); ok {
			if n := c.nodes[c.keyOf(team, name)]; n != nil && n.Invariant(v.ID) != nil {
				in.item, in.words = c.keyOf(team, name)+"#"+v.ID, c.upTo(c.keyOf(team, name))
				if i, had := at[in.item]; had {
					out[i].keys = append(out[i].keys, ref)
					return
				}
				in.changed = true
				at[in.item] = len(out)
				t, _, _ := strings.Cut(c.keyOf(team, name), "/")
				in.keys = append(in.keys, domainKeys(t, name, v.ID)...)
			}
		}
		out = append(out, in)
	}
	var own []string
	if doc.IsDomain() {
		own = c.upTo(key(doc.Team(), doc.DomainName()))
	}
	for _, v := range doc.Invariants() {
		add(v, v.ID, own)
		if doc.IsDomain() {
			// A domain document may name itself.
			out[len(out)-1].keys = append(out[len(out)-1].keys, domainKeys(doc.Team(), doc.DomainName(), v.ID)...)
		}
	}
	retired := map[string]bool{}
	for _, d := range append(slices.Clone(plan), doc) {
		for _, x := range d.Retires() {
			if team, name, ok := bp.ParseNode(x.For); ok && x.Block == bp.InvariantsInfo {
				retired[c.keyOf(team, name)+"#"+x.Ref] = true
			}
		}
	}
	// An id a nearer plan node has cannot be named further up.
	shadowed := map[string]bool{}
	for _, d := range slices.Backward(plan) {
		for _, v := range d.Invariants() {
			if !shadowed[v.ID] {
				shadowed[v.ID] = true
				add(v, bp.ParentRef+"#"+v.ID, nil)
			}
		}
	}
	seen := map[string]bool{}
	if doc.IsDomain() {
		seen[key(doc.Team(), doc.DomainName())] = true
	}
	for _, p := range c.Paths {
		for i, n := range p.Nodes {
			team, name := p.Refs[i].Team, n.DomainName()
			k := key(team, name)
			if seen[k] {
				continue
			}
			seen[k] = true
			for _, v := range c.nodes[k].Invariants() {
				item := k + "#" + v.ID
				if _, had := at[item]; had || retired[item] {
					continue
				}
				ref := name + "#" + v.ID
				if len(c.names[name]) > 1 {
					ref = team + "/" + ref
				}
				out = append(out, pathInvariant{ref: ref, statement: v.Statement, words: c.upTo(k), keys: domainKeys(team, name, v.ID), item: item})
			}
		}
	}
	return out
}
