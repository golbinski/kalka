package modelref

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
)

// chooser gives a number from 0 to n-1.
type chooser func(n int) int

func seeded(seed int64) chooser { return rand.New(rand.NewSource(seed)).Intn }

// fromBytes chooses by the bytes a fuzzer changes; 0 once they are used up.
func fromBytes(b []byte) chooser {
	return func(n int) int {
		if len(b) == 0 {
			return 0
		}
		v := int(b[0])
		b = b[1:]
		return v % n
	}
}

func (c chooser) oneIn(n int) bool { return c(n) == n-1 }

var terms = []string{"copy", "desk", "queue"}

// generate makes a valid trace: next follows a hidden order of each lane's
// steps, which is not the order they are written in.
func generate(c chooser) Trace {
	t := Trace{Lanes: []string{"business", "service", "code", "store", "ops"}[:1+c(5)]}
	size := 1 + c(12)
	if c.oneIn(12) {
		size = 1 + c(40)
	}
	density, links := 1+c(4), 1+c(4)
	lane := make([]int, size)
	rank := make([]int, size) // the hidden order
	for i := range lane {
		lane[i], rank[i] = c(len(t.Lanes)), c(1000)*size+i
	}
	id := func(i int) string { return fmt.Sprintf("s%d", i) }
	label := func(n int) string {
		if c.oneIn(n) {
			return "when so"
		}
		return ""
	}
	for i := 0; i < size; i++ {
		s := Step{ID: id(i), Lane: t.Lanes[lane[i]]}
		for j := 0; j < size; j++ {
			switch {
			case lane[j] == lane[i] && rank[j] > rank[i] && c(size) < density:
				s.Next = append(s.Next, Edge{id(j), label(3)})
			case lane[j] < lane[i] && c(size) < links:
				s.Realizes = append(s.Realizes, id(j))
			}
		}
		s.Change = []string{"", "", "", "new", "modified", "removed"}[c(6)]
		if c.oneIn(4) {
			s.Why = "it was so"
		}
		if lane[i] == 0 && c.oneIn(3) {
			s.Goals = append(s.Goals, fmt.Sprintf("G%d", 1+c(2)))
		}
		t.Steps = append(t.Steps, s)
	}
	m := build(t)
	loops := []int{12, 12, 3}[c(3)]
	for i := range t.Steps {
		for j := range t.Steps {
			if (i == j || m.prec[j][i]) && c.oneIn(loops) {
				t.Steps[i].Back = append(t.Steps[i].Back, Edge{id(j), label(2)})
			}
		}
	}
	for i := 0; i < 3; i++ {
		v := Invariant{ID: fmt.Sprintf("I%d", i+1)}
		for _, w := range terms {
			if c.oneIn(2) {
				v.Mentions = append(v.Mentions, w)
			}
		}
		t.Invariants = append(t.Invariants, v)
	}
	if c.oneIn(3) {
		return t // a trace without contracts
	}
	conds := []string{"c1", "c2", "x1"}
	for i := range t.Steps {
		s := &t.Steps[i]
		for _, k := range conds {
			if c.oneIn(5) {
				s.Requires = append(s.Requires, k)
			}
			if c.oneIn(4) {
				s.Ensures = append(s.Ensures, k)
			}
			if c.oneIn(6) {
				s.Ends = append(s.Ends, k)
			}
		}
		if c.oneIn(4) {
			s.Changes = append(s.Changes, terms[c(3)])
		}
		if c.oneIn(6) {
			s.Changes = append(s.Changes, terms[c(3)])
		}
		s.Changes = unique(s.Changes)
		if c.oneIn(4) {
			s.Guards = append(s.Guards, fmt.Sprintf("I%d", 1+c(3)))
		}
	}
	return t
}

// spoil makes one change that may break a rule, or not.
func spoil(c chooser, t Trace) Trace {
	t = clone(t)
	any := func() string { return t.Steps[c(len(t.Steps))].ID }
	s := &t.Steps[c(len(t.Steps))]
	switch c(9) {
	case 0:
		s.Next = append(s.Next, Edge{To: any()})
	case 1:
		s.Back = append(s.Back, Edge{To: any()})
	case 2:
		s.Realizes = append(s.Realizes, any())
	case 3:
		s.ID = any()
	case 4:
		s.Next = append(s.Next, Edge{To: "nowhere"})
	case 5:
		s.Goals = append(s.Goals, "G1")
	case 6:
		t.Lanes = append(t.Lanes, t.Lanes[c(len(t.Lanes))])
	case 7:
		t.Lanes = append(t.Lanes, "a", "b", "c", "d", "e")[:len(t.Lanes)+c(5)]
	case 8:
		t.Steps = nil
	}
	return t
}

func clone(t Trace) Trace {
	t.Lanes = slices.Clone(t.Lanes)
	t.Steps = slices.Clone(t.Steps)
	for i := range t.Steps {
		s := &t.Steps[i]
		s.Next, s.Back = slices.Clone(s.Next), slices.Clone(s.Back)
		s.Realizes, s.Goals = slices.Clone(s.Realizes), slices.Clone(s.Goals)
		s.Requires, s.Ensures = slices.Clone(s.Requires), slices.Clone(s.Ensures)
		s.Changes, s.Guards = slices.Clone(s.Changes), slices.Clone(s.Guards)
		s.Ends = slices.Clone(s.Ends)
	}
	return t
}

// document writes the trace as a blueprint, with the goals, invariants and
// terms it names. extra are lines to add under every step.
func document(t Trace, extra ...string) string {
	var b strings.Builder
	b.WriteString("---\nkalka_id: 7b0b3f5e-2c1a-4d8e-9f3b-1a2b3c4d5e6f\nkalka_owner: alice@library.example\n---\n# Returns\n\n" +
		"```goals\ngoal G1: Members know\ngoal G2: Nothing is lost\n```\n\n```glossary\n")
	for _, w := range terms {
		fmt.Fprintf(&b, "term %s: What the library calls so\n", w)
	}
	b.WriteString("```\n")
	if len(t.Invariants) > 0 {
		b.WriteString("\n```invariants\n")
		for _, v := range t.Invariants {
			fmt.Fprintf(&b, "invariant %s: This holds %s\n", v.ID, strings.Join(append([]string{"always"}, v.Mentions...), " and "))
		}
		b.WriteString("```\n")
	}
	b.WriteString("\n" + block(t, extra...))
	return b.String()
}

func block(t Trace, extra ...string) string {
	var b strings.Builder
	b.WriteString("```trace\n")
	named := map[string]bool{}
	cond := func(kw, c string) {
		fmt.Fprintf(&b, "  %s %s", kw, c)
		if !named[c] && !NoText(c) {
			b.WriteString(": this is so")
		}
		named[c] = true
		b.WriteString("\n")
	}
	edge := func(kw string, e Edge) {
		fmt.Fprintf(&b, "  %s %s", kw, e.To)
		if e.Label != "" {
			b.WriteString(": " + e.Label)
		}
		b.WriteString("\n")
	}
	list := func(kw string, xs []string) {
		for _, x := range xs {
			fmt.Fprintf(&b, "  %s %s\n", kw, x)
		}
	}
	for l, lane := range t.Lanes {
		if l > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "lane %s\n", lane)
		if slices.Index(t.Lanes, lane) != l {
			continue
		}
		for _, s := range t.Steps {
			if s.Lane != lane {
				continue
			}
			fmt.Fprintf(&b, "step %s: Do something\n", s.ID)
			for _, e := range s.Next {
				edge("next", e)
			}
			for _, e := range s.Back {
				edge("back", e)
			}
			list("realizes", s.Realizes)
			list("realizes", s.Goals)
			for _, c := range s.Requires {
				cond("requires", c)
			}
			for _, c := range s.Ensures {
				cond("ensures", c)
			}
			for _, c := range s.Ends {
				cond("ends", c)
			}
			list("changes", s.Changes)
			list("guards", s.Guards)
			if s.Change != "" {
				list("change", []string{s.Change})
			}
			if s.Why != "" {
				list("why", []string{s.Why})
			}
			for _, x := range extra {
				b.WriteString("  " + x + "\n")
			}
		}
	}
	b.WriteString("```\n")
	return b.String()
}

// inBlockOrder puts the steps in the order the block writes them, lane by
// lane, which is the order the model reads them in.
func inBlockOrder(t Trace) Trace {
	t.Steps = slices.Clone(t.Steps)
	slices.SortStableFunc(t.Steps, func(a, b Step) int {
		return slices.Index(t.Lanes, a.Lane) - slices.Index(t.Lanes, b.Lane)
	})
	return t
}
