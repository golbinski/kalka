package check

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// What if (docs/what-if.md, `kalka what-if`): four fixed questions to ask
// of the steps of a trace, with what the plan already says about each. It
// lays out facts and judges nothing.

// Question is one of the four, by its name.
type Question struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Halfway is asked only of a step with two effects or more.
const Halfway = "halfway"

// Questions are the four questions, in the order they are asked. They are
// written here and nowhere else in the code; the guide and docs/what-if.md
// are held to them by a test.
var Questions = []Question{
	{"missing", "What if it does not happen when it should?"},
	{"unwanted", "What if it happens when it should not, or a second time?"},
	{"mistimed", "What if it happens too early, too late or in another order?"},
	{Halfway, "What if it stops halfway?"},
}

// Reasons a step is not asked about.
const (
	LeftRealized  = "realized-below"
	LeftUnchanged = "unchanged"
)

// WhatIfList is what `kalka what-if` prints of one document.
type WhatIfList struct {
	Title     string     `json:"title"`
	Questions []Question `json:"questions"`
	// NotHere are the documents on the paths that are not held, and the
	// references that do not resolve, in the words of kalka context.
	NotHere []string `json:"not_here"`
	// NotLookedFor is set when a step asked about changes a term and a
	// document of the path is not here: an invariant could be missing.
	NotLookedFor bool          `json:"not_looked_for,omitempty"`
	Traces       []WhatIfTrace `json:"traces"`
}

// WhatIfTrace is one trace block.
type WhatIfTrace struct {
	// Trace counts the document's trace blocks from 1.
	Trace int    `json:"trace"`
	Title string `json:"title,omitempty"`
	Line  int    `json:"line"`
	// Errors: the block has errors, so it was not read.
	Errors bool `json:"errors,omitempty"`
	// Steps are those asked about, in block order; LeftOut the other live
	// ones.
	Steps   []WhatIfStep `json:"steps"`
	LeftOut []LeftOut    `json:"left_out"`
}

// LeftOut is a step that is not asked about, and why.
type LeftOut struct {
	Step   string `json:"step"`
	Reason string `json:"reason"`
}

// WhatIfStep is a step with the questions to ask of it and what the plan
// says about it.
type WhatIfStep struct {
	Step string `json:"step"`
	Lane string `json:"lane"`
	Text string `json:"text"`
	Line int    `json:"line"`
	// Ask are the names of the questions.
	Ask      []string          `json:"ask"`
	Requires []WhatIfRequire   `json:"requires,omitempty"`
	Ensures  []WhatIfCondition `json:"ensures,omitempty"`
	Ends     []WhatIfCondition `json:"ends,omitempty"`
	Changes  []WhatIfChange    `json:"changes,omitempty"`
	Guards   []WhatIfInvariant `json:"guards,omitempty"`
	Serves   []WhatIfGoal      `json:"serves,omitempty"`
}

// WhatIfRequire is a condition the step requires.
type WhatIfRequire struct {
	Name string `json:"name"`
	Text string `json:"text,omitempty"`
	// EnsuredBy are the earlier steps that ensure it; Assumed is set when
	// there are none and the lane assumes it.
	EnsuredBy []string `json:"ensured_by"`
	Assumed   bool     `json:"assumed,omitempty"`
}

// WhatIfCondition is a condition the step ensures or ends.
type WhatIfCondition struct {
	Name string `json:"name"`
	Text string `json:"text,omitempty"`
	// RequiredBy are the later steps that require it; of a condition the
	// step ends, those reached before a step ensures it again.
	RequiredBy []string `json:"required_by"`
}

// WhatIfChange is a term the step changes.
type WhatIfChange struct {
	Term string `json:"term"`
	// Unguarded are the invariants unguarded-change reports for it.
	Unguarded []WhatIfInvariant `json:"unguarded"`
}

// WhatIfInvariant is an invariant as the plan names it; Statement is ""
// when it is not here.
type WhatIfInvariant struct {
	Ref       string `json:"ref"`
	Statement string `json:"statement,omitempty"`
}

// WhatIfGoal is a goal the step serves; Text is "" when it is not here.
type WhatIfGoal struct {
	Goal string `json:"goal"`
	Text string `json:"text,omitempty"`
	// Through are the steps above that name it, none when the step does.
	Through []string `json:"through,omitempty"`
}

// WhatIf lists the questions for doc. step, when not "", names the one step
// to ask about, whichever the rule would leave out.
func WhatIf(doc *bp.Document, o Options, step string) (WhatIfList, error) {
	out := WhatIfList{Title: doc.Title(), Questions: slices.Clone(Questions), NotHere: []string{}, Traces: []WhatIfTrace{}}
	traces := doc.Traces()
	if step != "" && !slices.ContainsFunc(traces, func(t bp.Trace) bool { return t.Node(step) != nil }) {
		return out, noStep(traces, step)
	}
	x := &ctx{c: &AgentContext{}, doc: doc, o: o, lens: LensOf(doc, o)}
	x.notHere()
	for _, n := range x.c.Gaps.NotHere {
		out.NotHere = append(out.NotHere, n)
	}
	k := contractsIn(doc, x.lens.Domains, GlossaryOf(doc, x.lens.Domains), o.Docs)
	invs := pathInvariants(doc, x.lens.Domains, x.lens.Plan)
	for i := range traces {
		t := &traces[i]
		if step != "" && t.Node(step) == nil {
			continue
		}
		w := WhatIfTrace{Trace: t.Index + 1, Title: t.Title, Line: t.Line, Errors: !t.Valid(), Steps: []WhatIfStep{}, LeftOut: []LeftOut{}}
		marked := slices.ContainsFunc(t.Nodes, func(n bp.TraceNode) bool { return n.Change != "" })
		for j := range t.Nodes {
			n := &t.Nodes[j]
			switch {
			case step != "":
				if n.ID != step {
					continue
				}
			case !n.Live():
				continue
			case t.Realized(n.ID):
				w.LeftOut = append(w.LeftOut, LeftOut{n.ID, LeftRealized})
				continue
			case marked && n.Change == "":
				w.LeftOut = append(w.LeftOut, LeftOut{n.ID, LeftUnchanged})
				continue
			}
			s := x.whatIfStep(t, n, k.atRisk[i], invs)
			out.NotLookedFor = out.NotLookedFor || len(s.Changes) > 0 && !k.looked
			w.Steps = append(w.Steps, s)
		}
		out.Traces = append(out.Traces, w)
	}
	return out, nil
}

// noStep says that no trace has the step, and what there is.
func noStep(traces []bp.Trace, step string) error {
	var ids []string
	broken := ""
	for _, t := range traces {
		if !t.Valid() {
			broken = "; a trace with errors was not read, run kalka check"
		}
		for _, n := range t.Nodes {
			ids = append(ids, n.ID)
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("no trace of the document has a step %s%s", step, broken)
	}
	return fmt.Errorf("no trace of the document has a step %s; it has %s%s", step, strings.Join(ids, ", "), broken)
}

func (x *ctx) whatIfStep(t *bp.Trace, n *bp.TraceNode, risks []atRisk, invs []pathInvariant) WhatIfStep {
	s := WhatIfStep{Step: n.ID, Lane: n.Lane, Text: n.Text, Line: n.Line, Ask: []string{}}
	for _, q := range Questions {
		if q.Name != Halfway || len(n.Ensures)+len(n.Ends)+len(n.Changes) >= 2 {
			s.Ask = append(s.Ask, q.Name)
		}
	}
	text := func(c string) string {
		if k := t.Condition(c); k != nil {
			return k.Text
		}
		return ""
	}
	which := func(ids []string, has func(*bp.TraceNode) []string, c string) []string {
		out := []string{}
		for _, id := range ids {
			if slices.Contains(has(t.Node(id)), c) {
				out = append(out, id)
			}
		}
		return out
	}
	earlier, later := t.Earlier(n.ID), t.Later(n.ID)
	for _, c := range n.Requires {
		r := WhatIfRequire{Name: c, Text: text(c), EnsuredBy: which(earlier, func(n *bp.TraceNode) []string { return n.Ensures }, c)}
		r.Assumed = len(r.EnsuredBy) == 0 && slices.ContainsFunc(t.Assumes, func(a bp.Assumption) bool {
			return a.Lane == n.Lane && slices.Contains(a.Conditions, c)
		})
		s.Requires = append(s.Requires, r)
	}
	after := func(cs []string, reached func(c string) []string) (out []WhatIfCondition) {
		for _, c := range cs {
			out = append(out, WhatIfCondition{Name: c, Text: text(c), RequiredBy: which(reached(c), func(n *bp.TraceNode) []string { return n.Requires }, c)})
		}
		return out
	}
	s.Ensures = after(n.Ensures, func(string) []string { return later })
	s.Ends = after(n.Ends, func(c string) []string { return t.Without(n.ID, c) })
	for _, v := range n.Changes {
		c := WhatIfChange{Term: v, Unguarded: []WhatIfInvariant{}}
		for _, r := range risks {
			if r.node == n.ID && slices.Contains(r.values, v) {
				c.Unguarded = append(c.Unguarded, WhatIfInvariant{Ref: r.ref, Statement: r.statement})
			}
		}
		s.Changes = append(s.Changes, c)
	}
	for _, g := range n.Guards {
		s.Guards = append(s.Guards, WhatIfInvariant{Ref: g, Statement: x.statement(g, invs)})
	}
	for _, id := range append([]string{n.ID}, t.Above(n.ID)...) {
		for _, ref := range t.Node(id).Goals {
			i := slices.IndexFunc(s.Serves, func(g WhatIfGoal) bool { return g.Goal == ref })
			if i < 0 {
				i = len(s.Serves)
				s.Serves = append(s.Serves, WhatIfGoal{Goal: ref, Text: x.goalText(ref)})
			} else if len(s.Serves[i].Through) == 0 {
				continue // the step names it itself
			}
			if id != n.ID {
				s.Serves[i].Through = append(s.Serves[i].Through, id)
			}
		}
	}
	return s
}

// statement is what the invariant a guards line names says, in the words of
// the plan where it changes it; "" when it is not here.
func (x *ctx) statement(ref string, invs []pathInvariant) string {
	for _, v := range invs {
		if slices.Contains(v.keys, norm(ref)) {
			return v.statement
		}
	}
	// One the plan retires is not among those, and still says what it said.
	if r, ok := bp.ParseInvRef(ref); ok && r.Domain != "" && !r.IsParent() {
		if n, _ := x.lens.Domains.Lookup(r.Team, r.Domain); n != nil {
			if v := n.Invariant(r.ID); v != nil {
				return v.Statement
			}
		}
	}
	return ""
}

// goalText is the text of the goal a step's realizes names, "" when it is
// not here.
func (x *ctx) goalText(ref string) string {
	r, ok := bp.ParseInvRef(ref)
	if !ok {
		return ""
	}
	d := x.doc
	if r.IsParent() {
		d = GoalAbove(x.lens.Plan, r.ID)
	}
	if d == nil || d.Goal(r.ID) == nil {
		return ""
	}
	return d.Goal(r.ID).Text
}

// Markdown is the list as text, for a person or an agent to go through.
func (l WhatIfList) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# What if: %s\n\n", l.Title)
	if len(l.Traces) == 0 {
		b.WriteString("There is no trace, so there is nothing to ask about.\n")
		return b.String()
	}
	if slices.ContainsFunc(l.Traces, func(t WhatIfTrace) bool { return len(t.Steps) > 0 }) {
		b.WriteString("Ask these of each step below. Most answers will be \"nothing\" or \"the plan covers it\".\n\n")
		for _, q := range l.Questions {
			fmt.Fprintf(&b, "- **%s**: %s", q.Name, q.Text)
			if q.Name == Halfway {
				b.WriteString(" (where a step says so)")
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
		for _, n := range l.NotHere {
			fmt.Fprintf(&b, "- Not here: %s.\n", n)
		}
		if l.NotLookedFor {
			b.WriteString("- Invariants that mention what a step `changes`: not looked for.\n")
		}
		if len(l.NotHere) > 0 || l.NotLookedFor {
			b.WriteString("\n")
		}
	}
	for i, t := range l.Traces {
		if i > 0 {
			b.WriteString("\n")
		}
		if t.Title != "" {
			fmt.Fprintf(&b, "## %s, trace %d\n\n", t.Title, t.Trace)
		} else {
			fmt.Fprintf(&b, "## Trace %d\n\n", t.Trace)
		}
		t.write(&b)
	}
	return b.String()
}

func (t WhatIfTrace) write(b *strings.Builder) {
	if t.Errors {
		b.WriteString("Skipped: the block has errors. Run `kalka check`.\n")
		return
	}
	for i, s := range t.Steps {
		if i > 0 {
			b.WriteString("\n")
		}
		s.write(b)
	}
	if len(t.Steps) == 0 {
		b.WriteString("Nothing to ask about.")
		if len(t.LeftOut) == 0 {
			b.WriteString(" The plan removes every step.\n")
			return
		}
		b.WriteString(" ")
	} else if len(t.LeftOut) > 0 {
		b.WriteString("\n")
	}
	if len(t.LeftOut) == 0 {
		return
	}
	var why []string
	for _, r := range []string{LeftRealized, LeftUnchanged} {
		var ids []string
		for _, s := range t.LeftOut {
			if s.Reason == r {
				ids = append(ids, s.Step)
			}
		}
		if len(ids) == 0 {
			continue
		}
		them := "it"
		if len(ids) > 1 {
			them = "them"
		}
		says := "a step below realizes " + them
		if r == LeftUnchanged {
			says = "the plan does not change " + them
		}
		why = append(why, fmt.Sprintf("%s (%s)", strings.Join(ids, ", "), says))
	}
	fmt.Fprintf(b, "Not asked about: %s.\n", strings.Join(why, "; "))
}

func (s WhatIfStep) write(b *strings.Builder) {
	fmt.Fprintf(b, "### %s · %s\n\n", s.Step, s.Text)
	// fact is a line that starts with the line of the step it is about.
	fact := func(keyword, value, text, more string) {
		fmt.Fprintf(b, "- `%s %s`", keyword, value)
		if text != "" {
			b.WriteString(": " + text)
		}
		if more != "" {
			if !strings.HasSuffix(text, ".") {
				b.WriteString(".")
			}
			b.WriteString(" " + more)
		}
		b.WriteString("\n")
	}
	they := func(ids []string, verb string) string {
		if len(ids) == 1 {
			verb += "s"
		}
		return strings.Join(ids, ", ") + " " + verb + " it."
	}
	for _, r := range s.Requires {
		switch {
		case len(r.EnsuredBy) > 0:
			fact("requires", r.Name, r.Text, they(r.EnsuredBy, "ensure"))
		case r.Assumed:
			fact("requires", r.Name, r.Text, "The lane assumes it.")
		default:
			fact("requires", r.Name, r.Text, "No earlier step ensures it.")
		}
	}
	after := func(keyword string, cs []WhatIfCondition, none string) {
		for _, c := range cs {
			more := none
			if len(c.RequiredBy) > 0 {
				more = they(c.RequiredBy, "require")
			}
			fact(keyword, c.Name, c.Text, more)
		}
	}
	after("ensures", s.Ensures, "No later step requires it.")
	after("ends", s.Ends, "No later step requires it while it is ended.")
	for _, c := range s.Changes {
		var names []string
		for _, v := range c.Unguarded {
			names = append(names, v.Ref+", "+v.Statement)
		}
		switch len(names) {
		case 0:
			fact("changes", c.Term, "", "")
		case 1:
			fact("changes", c.Term, "", "Not in `guards`: "+names[0])
		default:
			fact("changes", c.Term, "", "Not in `guards`:")
			for _, n := range names {
				fmt.Fprintf(b, "  - %s\n", n)
			}
		}
	}
	for _, g := range s.Guards {
		fact("guards", g.Ref, cmp.Or(g.Statement, "not here"), "")
	}
	for _, g := range s.Serves {
		through := ""
		if len(g.Through) > 0 {
			through = ", through " + strings.Join(g.Through, ", ")
		}
		fmt.Fprintf(b, "- Serves %s%s: %s\n", g.Goal, through, cmp.Or(g.Text, "not here"))
	}
	if slices.Contains(s.Ask, Halfway) {
		fmt.Fprintf(b, "- Ask **%s** too.\n", Halfway)
	}
}
