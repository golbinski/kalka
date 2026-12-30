package check

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// The baseline tests of a plan (docs/tests.md, `kalka tests`): the routes
// through the first lane of each trace, in the words of the business, with
// the goals they reach and the invariants that hold at their end. It is read
// from the plan and knows nothing of the code.

// TestList is what `kalka tests` prints of one document.
type TestList struct {
	Title string `json:"title"`
	// NotHere are the documents on the paths that are not held, and the
	// references that do not resolve, in the words of kalka context.
	NotHere []string    `json:"not_here"`
	Traces  []TestTrace `json:"traces"`
}

// TestTrace is one trace block.
type TestTrace struct {
	// Trace counts the document's trace blocks from 1.
	Trace int    `json:"trace"`
	Title string `json:"title,omitempty"`
	Line  int    `json:"line"`
	// Errors: the block has errors, so it was not read.
	Errors bool   `json:"errors,omitempty"`
	Tests  []Test `json:"tests"`
	// Findings are the unestablished conditions of all lanes: the plan does
	// not keep them, so a test of such a route fails.
	Findings []bp.Divergence `json:"findings"`
}

// Test is one route to test.
type Test struct {
	Route []bp.RouteStep `json:"route"`
	// Changed: the plan changes a step of the route, or one that realizes it.
	Changed bool     `json:"changed"`
	Start   string   `json:"start"`
	When    []string `json:"when"`
	End     string   `json:"end"`
	// Goals and Always have no text where the document that has it is not here.
	Goals  []WhatIfGoal      `json:"goals"`
	Always []WhatIfInvariant `json:"always"`
}

// Tests lists the baseline tests of doc.
func Tests(doc *bp.Document, o Options) TestList {
	out := TestList{Title: doc.Title(), NotHere: []string{}, Traces: []TestTrace{}}
	x := &ctx{c: &AgentContext{}, doc: doc, o: o, lens: LensOf(doc, o)}
	x.notHere()
	out.NotHere = append(out.NotHere, x.c.Gaps.NotHere...)
	invs := pathInvariants(doc, x.lens.Domains, x.lens.Plan)
	traces := doc.Traces()
	for i := range traces {
		t := &traces[i]
		tt := TestTrace{Trace: t.Index + 1, Title: t.Title, Line: t.Line, Errors: !t.Valid(), Tests: []Test{}, Findings: []bp.Divergence{}}
		if t.Valid() {
			for _, route := range t.Ways() {
				tt.Tests = append(tt.Tests, x.test(t, route, invs))
			}
			for _, d := range t.Divergences {
				if d.Class == bp.DivUnestablished {
					tt.Findings = append(tt.Findings, d)
				}
			}
		}
		out.Traces = append(out.Traces, tt)
	}
	return out
}

func (x *ctx) test(t *bp.Trace, route []bp.RouteStep, invs []pathInvariant) Test {
	out := Test{Route: route, When: []string{}, Goals: []WhatIfGoal{}, Always: []WhatIfInvariant{}}
	for i, s := range route {
		if i > 0 {
			from := t.Node(route[i-1].Step)
			edges := from.Next
			if s.By == "back" {
				edges = from.Back
			}
			for _, e := range edges {
				if e.To == s.Step && e.Label != "" {
					out.When = append(out.When, e.Label)
				}
			}
		}
		n := t.Node(s.Step)
		below := t.Below(n.ID)
		out.Changed = out.Changed || slices.ContainsFunc(append(below, n), func(n *bp.TraceNode) bool { return n.Change != "" })
		if !n.Live() {
			continue
		}
		if out.Start == "" {
			out.Start = n.Text
		}
		if s.By != "back" {
			out.End = n.Text
		}
		for _, g := range n.Goals {
			if !slices.ContainsFunc(out.Goals, func(o WhatIfGoal) bool { return o.Goal == g }) {
				out.Goals = append(out.Goals, WhatIfGoal{Goal: g, Text: x.goalText(g)})
			}
		}
		for _, n := range append([]*bp.TraceNode{n}, below...) {
			if !n.Live() {
				continue
			}
			for _, g := range n.Guards {
				if !slices.ContainsFunc(out.Always, func(o WhatIfInvariant) bool { return norm(o.Ref) == norm(g) }) {
					out.Always = append(out.Always, WhatIfInvariant{Ref: g, Statement: x.statement(g, invs)})
				}
			}
		}
	}
	// The flow goes on where a back edge leads, so the end says where.
	if last := route[len(route)-1]; last.By == "back" {
		out.End += ", then again from " + last.Step
		if n := t.Node(last.Step); n.Live() {
			out.End += ": " + n.Text
		}
	}
	return out
}

// Markdown is the list as text.
func (l TestList) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Tests: %s\n\n", l.Title)
	if len(l.Traces) == 0 {
		b.WriteString("There is no trace, so there is nothing to test.\n")
		return b.String()
	}
	b.WriteString("The least to test, from the plan. Add what the implementation needs: edge cases, errors, limits.\n")
	for i, n := range l.NotHere {
		if i == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "- Not here: %s.\n", n)
	}
	for _, t := range l.Traces {
		if t.Title != "" {
			fmt.Fprintf(&b, "\n## %s, trace %d\n", t.Title, t.Trace)
		} else {
			fmt.Fprintf(&b, "\n## Trace %d\n", t.Trace)
		}
		switch {
		case t.Errors:
			b.WriteString("\nSkipped: the block has errors. Run `kalka check`.\n")
		case len(t.Tests) == 0:
			b.WriteString("\nNothing to test: the plan removes every step of the first lane.\n")
		}
		for _, r := range t.Tests {
			r.write(&b)
		}
		if len(t.Findings) > 0 {
			b.WriteString("\n### The plan does not keep this\n\n")
			for _, d := range t.Findings {
				fmt.Fprintf(&b, "- step %s: %s\n", d.Node, d.Text())
			}
		}
	}
	return b.String()
}

func (r Test) write(b *strings.Builder) {
	b.WriteString("\n### " + bp.RouteText(r.Route))
	if r.Changed {
		b.WriteString(" (changed)")
	}
	fmt.Fprintf(b, "\n\n- Start: %s\n", r.Start)
	if len(r.When) > 0 {
		fmt.Fprintf(b, "- When: %s\n", strings.Join(r.When, "; "))
	}
	fmt.Fprintf(b, "- End: %s\n", r.End)
	for _, g := range r.Goals {
		fmt.Fprintf(b, "- %s: %s\n", g.Goal, cmp.Or(g.Text, "not here"))
	}
	for _, v := range r.Always {
		fmt.Fprintf(b, "- Always `%s`: %s\n", v.Ref, cmp.Or(v.Statement, "not here"))
	}
}
