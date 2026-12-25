package blueprint

import (
	"fmt"
	"slices"

	"github.com/golbinski/kalka/internal/rules"
)

// GoalsInfo is the first word of a goals block's fence (spec 6.18).
const GoalsInfo = "goals"

// Goal is a goal of a plan node (spec 6.18): an outcome the plan wants. A
// goal no other goal serves is the acceptance level.
type Goal struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Realizes are the goals it serves: the id of a goal of the same
	// document, or parent#<id> for one of a plan node above (the nearest
	// that has it).
	Realizes []string `json:"realizes,omitempty"`
	// Section is the slug of the heading above its block: its comment
	// anchor is §<section>#<id>.
	Section string `json:"section,omitempty"`
	Line    int    `json:"line"`
	// realizesAt is the line of each realizes, for diagnostics.
	realizesAt map[string]int
}

// RealizesLine is the line of g's realizes r, or g's own line.
func (g Goal) RealizesLine(r string) int {
	if l, ok := g.realizesAt[r]; ok {
		return l
	}
	return g.Line
}

// Goals returns the goals of the document's goals blocks, in order.
func (d *Document) Goals() []Goal { return d.goals }

// Goal returns the document's goal with this id, or nil.
func (d *Document) Goal(id string) *Goal {
	for i := range d.goals {
		if d.goals[i].ID == id {
			return &d.goals[i]
		}
	}
	return nil
}

// HasGoal reports whether slug#id names a goal under that heading: a
// comment anchor.
func (d *Document) HasGoal(slug, id string) bool {
	g := d.Goal(id)
	return g != nil && g.Section == slug
}

// GoalClaim is a goal's or a first-lane trace step's realizes naming a
// goal: what a document says serves that goal.
type GoalClaim struct {
	// ID and Text are the goal's or the step's; Step is set for a step,
	// with its trace and the heading above it.
	ID      string `json:"id"`
	Text    string `json:"text"`
	Step    bool   `json:"step,omitempty"`
	Trace   int    `json:"trace,omitempty"`
	Section string `json:"section,omitempty"`
	Line    int    `json:"line"`
	// Ref is the reference as written: G3 or parent#G1.
	Ref string `json:"ref"`
}

// GoalClaims are the realizes of the document's goals and of its live
// first-lane trace steps that name a goal.
func (d *Document) GoalClaims() []GoalClaim {
	var out []GoalClaim
	for _, g := range d.goals {
		for _, r := range g.Realizes {
			out = append(out, GoalClaim{ID: g.ID, Text: g.Text, Section: g.Section, Line: g.RealizesLine(r), Ref: r})
		}
	}
	for _, t := range d.traces {
		for _, n := range t.Nodes {
			if !n.Live() {
				continue
			}
			for _, r := range n.Goals {
				out = append(out, GoalClaim{ID: n.ID, Text: n.Text, Step: true, Trace: t.Index, Section: t.Section, Line: n.Line, Ref: r})
			}
		}
	}
	return out
}

// goalNames are the goals the fences define: the trace blocks are read
// before them, and a step of a lower lane may not name one (realizes-not-above).
func goalNames(fences []fence) map[string]bool {
	out := map[string]bool{}
	for _, f := range fences {
		if f.word == GoalsInfo {
			for _, it := range (&langParser{lang: goalsLang, base: f.line}).parse(f.source) {
				out[it.Name] = true
			}
		}
	}
	return out
}

// buildGoals reads the goals blocks and checks what needs no other
// document: the form of realizes, the goals of this document it names, and
// goals that realize each other in a circle (spec 6.18).
func (d *Document) buildGoals(fences []fence) {
	n := 0
	byID := map[string]int{}
	for _, f := range fences {
		if f.word != GoalsInfo {
			continue
		}
		n++
		what := fmt.Sprintf("goals %d", n)
		p := &langParser{lang: goalsLang, base: f.line}
		section := ""
		if h := d.sectionHeading(f.line); h != nil {
			section = h.Slug
		}
		p.fence(f.info, f.raw)
		items := p.parse(f.source)
		if len(items) == 0 && len(p.errors) == 0 {
			p.fail(rules.BlockEmpty, "", f.line, "the block is empty; write goal G1: <the outcome>")
		}
		for _, it := range items {
			g := Goal{ID: it.Name, Text: it.Text, Line: it.Line, Section: section, Realizes: it.values("realizes"), realizesAt: it.lines("realizes")}
			for _, r := range g.Realizes {
				if ref, ok := ParseInvRef(r); !ok || (ref.Domain != "" && !ref.IsParent()) {
					p.fail(rules.RealizesNotAGoal, g.ID, g.RealizesLine(r), "realizes names a goal of this document (G1) or of a plan node above (parent#G1), not %q", r)
				}
			}
			if first, dup := byID[g.ID]; dup {
				p.twice(g.ID, g.Line, first)
				continue
			}
			byID[g.ID] = g.Line
			d.goals = append(d.goals, g)
		}
		d.blockProblems(what, "", p.errors, p.warns)
	}
	// An own realizes names a goal of this document.
	for _, c := range d.GoalClaims() {
		ref, ok := ParseInvRef(c.Ref)
		if !ok || ref.Domain != "" || d.Goal(ref.ID) != nil {
			continue
		}
		what := "goal"
		if c.Step {
			what = fmt.Sprintf("trace %d, step", c.Trace+1)
		}
		hint := CaseHint(ref.ID, "", d.GoalIDs())
		if hint == "" {
			hint = "; a goal of a plan node above is parent#" + c.Ref
		}
		p := NewProblem(rules.UnknownGoal, c.Line, fmt.Sprintf("%s %s: realizes %s, which is not a goal of this document%s", what, c.ID, c.Ref, hint))
		p.Node = c.ID
		d.problems = append(d.problems, p)
	}
	// Own goals that realize each other in a circle, reported once, on
	// the circle's first goal.
	above := d.goalsAbove()
	for _, g := range d.goals {
		if path := goalCircle(above, g.ID); path != nil && g.ID == slices.MinFunc(path, d.goalOrder) {
			p := NewProblem(rules.GoalCycle, g.Line, fmt.Sprintf("goal %s realizes itself through %v; a goal serves goals above it, so one of these realizes is the wrong way round", g.ID, path[1:]))
			p.Node = g.ID
			d.problems = append(d.problems, p)
		}
	}
}

// goalOrder orders goal ids by their line.
func (d *Document) goalOrder(a, b string) int {
	return d.Goal(a).Line - d.Goal(b).Line
}

// goalsAbove are, per own goal, the own goals it realizes.
func (d *Document) goalsAbove() map[string][]string {
	above := make(map[string][]string, len(d.goals))
	for _, g := range d.goals {
		above[g.ID] = nil
	}
	for _, g := range d.goals {
		for _, r := range g.Realizes {
			ref, ok := ParseInvRef(r)
			if !ok || ref.Domain != "" {
				continue
			}
			if _, own := above[ref.ID]; own {
				above[g.ID] = append(above[g.ID], ref.ID)
			}
		}
	}
	return above
}

// goalCircle is the path of own realizes from id back to id, or nil. Each
// goal is entered once, however many goals share it: one that did not lead
// back to id the first time does not on another way either.
func goalCircle(above map[string][]string, id string) []string {
	entered := map[string]bool{id: true}
	var walk func(cur string, path []string) []string
	walk = func(cur string, path []string) []string {
		for _, up := range above[cur] {
			if up == id {
				return append(path, id)
			}
			if entered[up] {
				continue
			}
			entered[up] = true
			if p := walk(up, append(path, up)); p != nil {
				return p
			}
		}
		return nil
	}
	return walk(id, []string{id})
}
