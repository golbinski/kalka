package blueprint

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// contractDivs are the contract classes as class:node[nodes]@lane=names.
func contractDivs(tr Trace) []string {
	var out []string
	for _, d := range tr.Divergences {
		if len(d.Names) == 0 && d.Class != DivPartlyReached {
			continue
		}
		s := d.Class + ":" + d.Node + "[" + strings.Join(d.Nodes, ",") + "]"
		if d.Lane != "" {
			s += "@" + d.Lane
		}
		if len(d.Names) > 0 {
			s += "=" + strings.Join(d.Names, ",")
		}
		out = append(out, s)
	}
	return out
}

func parsed(t *testing.T, src string) (*Document, Trace) {
	t.Helper()
	d := traceDoc(t, block(src))
	tr := d.Traces()[0]
	if !tr.Valid() {
		t.Fatalf("invalid: %+v", tr.Errors)
	}
	return d, tr
}

func TestContractDivergences(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		// A condition only one arm establishes does not hold where they meet.
		{"diamond, one arm", ty("code",
			"C1 code a | next: [C2, C3]", "C2 code b | ensures: held | next: [C4]", "C3 code c | next: [C4]", "C4 code d | requires: held"),
			[]string{"unestablished:C4[C1]=held"}},
		{"diamond, both arms", ty("code",
			"C1 code a | next: [C2, C3]", "C2 code b | ensures: held | next: [C4]", "C3 code c | ensures: held | next: [C4]", "C4 code d | requires: held"),
			nil},
		{"before the branch", ty("code",
			"C1 code a | ensures: held | next: [C2, C3]", "C2 code b | next: [C4]", "C3 code c | next: [C4]", "C4 code d | requires: held"),
			nil},
		// A step that ends it is named, and a start only where it is missing too.
		{"ended on the way", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | ends: held | next: [C3]", "C3 code c | requires: held"),
			[]string{"unestablished:C3[C2]=held"}},
		{"ended on one arm", ty("code",
			"C1 code a | ensures: held | next: [C2, C3]", "C2 code b | ends: held | next: [C4]", "C3 code c | next: [C4]", "C4 code d | requires: held"),
			[]string{"unestablished:C4[C2]=held"}},
		{"ended and true again", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | ends: held | next: [C3]", "C3 code c | ensures: held | next: [C4]", "C4 code d | requires: held"),
			nil},
		{"needed and ended by one step", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | requires: held | ends: held"),
			nil},
		{"assumed, then ended", ty("code",
			"C1 code a | next: [C2]", "C2 code b | ends: held | next: [C3]", "C3 code c | requires: held"),
			[]string{"unestablished:C3[C2]=held"}},
		{"ended by a removed step", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | ends: held | change: removed | next: [C3]", "C3 code c | requires: held"),
			nil},
		{"ended and ensured", ty("code",
			"C1 code a | ends: held | ensures: held | next: [C2]", "C2 code b | requires: held"),
			nil},
		{"missing and ended", ty("code",
			"C1 code a | next: [C2]", "C2 code b | ends: held | next: [C3]", "C3 code c | requires: held", "C4 code d | ensures: held"),
			[]string{"unestablished:C3[C1,C2]=held"}},
		// Only the starts whose route misses it are named.
		{"several starts", ty("code",
			"C1 code a | ensures: held | next: [C3]", "C2 code b | next: [C3]", "C3 code c | requires: held"),
			[]string{"unestablished:C3[C2]=held"}},
		// A removed step passes conditions on and establishes none.
		{"removed on the route", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | change: removed | next: [C3]", "C3 code c | requires: held"),
			nil},
		{"established by a removed step", ty("code",
			"C1 code a | ensures: held | change: removed | next: [C2]", "C2 code b | requires: held | next: [C3]", "C3 code c | ensures: held"),
			[]string{"unestablished:C2[C1]=held"}},
		// Nothing in the lane establishes it: an assumption, not a gap.
		{"required by the start", ty("code", "C1 code a | requires: held | next: [C2]", "C2 code b"), nil},
		// The lane establishes it, but too late.
		{"established later", ty("code", "C1 code a | requires: held | next: [C2]", "C2 code b | ensures: held"),
			[]string{"unestablished:C1[C1]=held"}},
		// The first time round it is not there yet.
		{"a loop makes it true too late", ty("code",
			"C1 code a | requires: held | next: [C2]", `C2 code b | ensures: held | back: {C1: "while copies remain"}`),
			[]string{"unestablished:C1[C1]=held"}},
		// Routes go round loops: what a step ends is gone the next time.
		{"used up in a loop", ty("business",
			"H1 business a | ensures: held | next: [H2]", "H2 business b | requires: held | next: [H3]", `H3 business c | ends: held | back: {H2: "another waits"}`),
			[]string{"unestablished:H2[H3]=held"}},
		{"used up by the step itself", ty("business",
			"H1 business a | ensures: held | next: [H2]", `H2 business b | requires: held | ends: held | back: {H2: "another waits"}`),
			[]string{"unestablished:H2[H2]=held"}},
		{"a loop entered from the side", ty("code",
			"C1 code a | next: [C2, C4]", "C2 code b | ensures: found | next: [C3]", "C3 code c | requires: found | next: [C4]", `C4 code d | back: {C3: "try again"}`),
			[]string{"unestablished:C3[C1]=found"}},
		// From empty sets this one would be found missing.
		{"kept true round a loop", ty("business",
			"H1 business a | ensures: held | next: [H2]", "H2 business b | requires: held | next: [H3]", `H3 business c | requires: held | back: {H2: "another waits"} | next: [H4]`, "H4 business d | requires: held"),
			nil},
		{"a loop back to a start that assumes it", ty("code",
			"C1 code a | requires: open | next: [C2]", `C2 code b | ends: open | back: {C1: "again"}`),
			[]string{"unestablished:C1[C2]=open"}},
		{"made true again before the loop returns", ty("code",
			"C1 code a | ensures: held | next: [C2]", "C2 code b | requires: held | ends: held | next: [C3]", `C3 code c | ensures: held | back: {C2: "again"}`),
			nil},
		// A step's own ensures never meets its requires.
		{"own ensures", ty("code", "C1 code a | requires: held | ensures: held"),
			[]string{"unestablished:C1[C1]=held"}},
		// Conditions of another lane do not flow here.
		{"lanes apart", ty("business, code",
			"B1 business a | ensures: held", "C1 code x | realizes: [B1] | ensures: held | next: [C2]", "C2 code y | requires: held | realizes: [B1]"),
			nil},
		// Several realizers each provide part.
		{"covered together", ty("business, code",
			"B1 business a | ensures: [held, told]", "C1 code x | realizes: [B1] | ensures: held | next: [C2]", "C2 code y | realizes: [B1] | ensures: told"),
			nil},
		{"dropped", ty("business, code",
			"B1 business a | ensures: [held, told, logged]", "C1 code x | realizes: [B1] | ensures: told"),
			[]string{"dropped:B1[C1]@code=held,logged"}},
		// Unrealized says it already; a removed realizer provides nothing.
		{"dropped needs realizers", ty("business, code",
			"B1 business a | ensures: held | next: [B2]", "B2 business b", "C1 code x | realizes: [B2] | next: [C2]", "C2 code y | realizes: [B1] | ensures: held | change: removed"),
			nil},
		// Three lanes chain; a direct link over a lane is checked as any.
		{"three lanes", ty("business, service, code",
			"B1 business a | ensures: held", "S1 service s | realizes: [B1] | ensures: held", "C1 code x | realizes: [S1]"),
			[]string{"dropped:S1[C1]@code=held"}},
		{"over a skipped lane", ty("business, service, code",
			"B1 business a | ensures: held | next: [B2]", "B2 business b", "S1 service s | realizes: [B2]", "C1 code x | realizes: [B1]"),
			[]string{"dropped:B1[C1]@code=held"}},
		// A route asks only when it passes no goal at all.
		{"a goal on each arm", ty("business",
			"B1 business a | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c | realizes: G2"), nil},
		{"an arm without a goal", ty("business",
			"B1 business a | requires: queued | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c | next: [B4]", "B4 business d"),
			[]string{"partly-reached:B4[]"}},
		{"two arms without a goal", ty("business",
			"B1 business a | next: [B2, B3, B4]", "B2 business b | realizes: G1", "B3 business c", "B4 business d"),
			[]string{"partly-reached:B3[]", "partly-reached:B4[]"}},
		{"reached before the branch", ty("business",
			"B1 business a | requires: queued | realizes: G1 | next: [B2, B3]", "B2 business b", "B3 business c"), nil},
		{"no goal named", ty("business",
			"B1 business a | next: [B2, B3]", "B2 business b", "B3 business c"), nil},
		{"only a removed step names a goal", ty("business",
			"B1 business a | next: [B2, B3]", "B2 business b | realizes: G1 | change: removed", "B3 business c"), nil},
		// Routes through removed steps count, and a removed step reaches nothing.
		{"through a removed step", ty("business",
			"B1 business a | next: [B2, B3]", "B2 business b | realizes: G1 | next: [B4]", "B3 business c | realizes: G1 | change: removed | next: [B4]", "B4 business d"),
			[]string{"partly-reached:B4[]"}},
		{"a loop to an arm without a goal", ty("business",
			"B1 business a | next: [B2, B4]", "B2 business b | realizes: G1 | next: [B3]", "B3 business c | next: [B4, B5]",
			`B4 business d | back: {B3: "found"} | next: [B6]`, "B5 business e", "B6 business f | realizes: G1"),
			[]string{"partly-reached:B5[]"}},
		{"a loop round the goal", ty("business",
			"B1 business a | next: [B2]", `B2 business b | realizes: G1 | back: {B1: "again"} | next: [B3]`, "B3 business c"),
			nil},
		// What nothing in the lane makes true is asked about once.
		{"assumed", ty("code", "A1 code a | next: [A2]", "A2 code b | next: [A3]", "A3 code c | requires: held"),
			[]string{"assumed:A3[A1]@code=held"}},
		{"assumed, said at the start", ty("code", "A1 code a | requires: held | next: [A2]", "A2 code b | next: [A3]", "A3 code c | requires: held"), nil},
		{"assumed, made true on one route", ty("code", "A1 code a | next: [A2, A3]", "A2 code b | ensures: held | next: [A3]", "A3 code c | requires: held"),
			[]string{"unestablished:A3[A1]=held"}},
		{"assumed, said at one start of two", ty("code", "A1 code a | requires: held | next: [A3]", "A2 code b | next: [A3]", "A3 code c | requires: held"),
			[]string{"assumed:A3[A2]@code=held"}},
		{"assumed by two steps", ty("code", "A1 code a | next: [A2]", "A2 code b | requires: held | next: [A3]", "A3 code c | requires: held"),
			[]string{"assumed:A2[A1]@code=held"}},
		{"assumed, ensured by a removed step", ty("code", "A1 code a | ensures: held | change: removed | next: [A2]", "A2 code b | requires: held"),
			[]string{"unestablished:A2[A1]=held"}},
		{"assumed in a loop", ty("code", "A1 code a | next: [A2]", "A2 code b | requires: held | next: [A3]", `A3 code c | requires: held | back: {A2: "again"}`),
			[]string{"assumed:A2[A1]@code=held"}},
		{"assumed past an end of it", ty("code", "A1 code a | next: [A2, A3]", "A2 code b | ends: held | next: [A4]", "A3 code c | requires: held", "A4 code d | requires: held"),
			[]string{"assumed:A3[A1]@code=held", "unestablished:A4[A2]=held"}},
		{"the order", ty("business, code",
			"B1 business a | ensures: [held, told] | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c",
			"C1 code x | realizes: [B1] | ensures: held | next: [C3]", "C2 code y | realizes: [B2] | next: [C3]", "C3 code z | realizes: [B3] | requires: held"),
			[]string{"dropped:B1[C1]@code=told", "partly-reached:B3[]", "unestablished:C3[C2]=held"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, tr := parsed(t, c.src)
			if got := contractDivs(tr); !slices.Equal(got, c.want) {
				t.Fatalf("\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

// What only a removed step ensures is no assumption: without it, there is a
// gap.
func TestAssumptions(t *testing.T) {
	_, tr := parsed(t, ty("business, code",
		"B1 business a | requires: [queued, open] | ensures: open | next: [B2]", "B2 business b | requires: known",
		"C1 code x | realizes: [B1] | requires: queued | ensures: open | change: removed | next: [C2]", "C2 code y | realizes: [B2] | requires: open"))
	want := []Assumption{{"business", []string{"queued", "known"}}}
	if !reflect.DeepEqual(tr.Assumes, want) {
		t.Fatalf("assumes %+v", tr.Assumes)
	}
	if got := contractDivs(tr); !slices.Contains(got, "unestablished:C2[C1]=open") {
		t.Errorf("%q", got)
	}
}

// Where a condition gets its text, and what is said when it does not.
func TestConditionDeclarations(t *testing.T) {
	d, tr := parsed(t, `lane business
step B1: A member returns a copy
  ensures returned
  next B2
step B2: The queue head is told
  requires returned: the loan is closed
  ensures returned: the copy is back
  requires queued: `+strings.Repeat("a", 101)+`
  requires queued
  ensures told
  changes queue head
  changes Queue  Head
  back B2
`)
	want := []Condition{
		{"returned", "the loan is closed", "B2", "requires", "B1", 12},
		{"queued", strings.Repeat("a", 101), "B2", "requires", "B2", 17},
		{"told", "", "", "", "B2", 19},
	}
	if !reflect.DeepEqual(tr.Conditions, want) {
		t.Fatalf("conditions %+v", tr.Conditions)
	}
	n := tr.Node("B2")
	if !slices.Equal(n.Requires, []string{"returned", "queued"}) || !slices.Equal(n.Ensures, []string{"returned", "told"}) || !slices.Equal(n.Changes, []string{"queue head"}) {
		t.Fatalf("step %+v", n)
	}
	if got := strings.Join(tcodes(tr.Warnings), " "); got != "condition-text-repeated text-too-long reference-repeated condition-required-and-ensured reference-repeated back-unlabelled" {
		t.Fatalf("warnings %s: %+v", got, tr.Warnings)
	}
	if got := strings.Join(tcodes(tr.Notes), " "); got != "condition-without-text" {
		t.Fatalf("notes %s", got)
	}
	// Notes are diagnostics of severity note: they fail no check.
	for _, p := range d.Problems() {
		if p.Rule == "condition-without-text" && p.Severity != Note {
			t.Errorf("%s is %s", p.Rule, p.Severity)
		}
	}
}

func TestContractLexis(t *testing.T) {
	for _, c := range []struct{ line, code string }{
		{"requires", "value-missing"},
		{"requires returned:", "value-missing"},
		{"requires the loan is closed", "reference-with-spaces"},
		{"ensures 1st: the loan is closed", "name-invalid"},
		{"ensures: returned", "colon-after-keyword"},
		{"changes", "value-missing"},
		{"change loan", "value-not-allowed"},
	} {
		tr := traceDoc(t, block("lane business\nstep B1: A member returns a copy\n  "+c.line+"\n")).Traces()[0]
		if tr.Valid() || tr.Errors[0].Rule != c.code {
			t.Errorf("%q: %+v, want %s", c.line, tr.Errors, c.code)
		}
		if tr.Conditions != nil || tr.Assumes != nil {
			t.Errorf("%q: a block with errors has conditions", c.line)
		}
	}
}

// A condition's name is one of the document's names, and a comment anchor.
func TestConditionNames(t *testing.T) {
	src := "# Returns\n\n## Goals\n\n```goals\ngoal told: The queue head knows\n```\n\n```glossary\nterm Held: Kept for a member\n```\n\n## Flow\n\n" +
		block("lane business\nstep B1: A copy is back\n  ensures returned: x\n  ensures told: y\n  ensures held: z\n  ensures B1: w\n") +
		"\n## Desk\n\n" + block("lane desk\nstep D1: The desk checks\n  requires returned\n")
	d, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var clash []string
	for _, p := range d.Problems() {
		if p.Rule == "name-used-twice" {
			clash = append(clash, p.Node)
		}
	}
	if !slices.Equal(clash, []string{"told", "held", "B1", "returned"}) {
		t.Fatalf("clashes %v", clash)
	}
	if !d.HasAnchor("flow#returned") || d.HasAnchor("goals#returned") || d.HasAnchor("flow#other") {
		t.Fatal("anchors")
	}
}

// The route of a record is one example, the same on every machine: the
// fewest back edges, then the fewest steps, then the first in the block.
func TestRoutes(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"used up in a loop", ty("business",
			"H1 business a | ensures: held | next: [H2]", "H2 business b | requires: held | next: [H3]", `H3 business c | ends: held | back: {H2: "another waits"}`),
			"H1 → H2 → H3 → back H2"},
		{"used up by the step itself", ty("business",
			"H1 business a | ensures: held | next: [H2]", `H2 business b | requires: held | ends: held | back: {H2: "another waits"}`),
			"H1 → H2 → back H2"},
		{"a loop entered from the side", ty("code",
			"C1 code a | next: [C2, C4]", "C2 code b | ensures: found | next: [C3]", "C3 code c | requires: found | next: [C4]", `C4 code d | back: {C3: "try again"}`),
			"C1 → C4 → back C3"},
		{"a goal missed through a loop", ty("business",
			"B1 business a | next: [B2, B4]", "B2 business b | realizes: G1 | next: [B3]", "B3 business c | next: [B4, B5]",
			`B4 business d | back: {B3: "found"} | next: [B6]`, "B5 business e", "B6 business f | realizes: G1"),
			"B1 → B4 → back B3 → B5"},
		{"a start", ty("code", "C1 code a | requires: held | next: [C2]", "C2 code b | ensures: held"), "C1"},
		{"assumed and used up", ty("business",
			"H1 business a | requires: open | next: [H2]", `H2 business b | ends: open | back: {H1: "again"}`),
			"H1 → H2 → back H1"},
		{"no loop where a longer way needs none", ty("code",
			"C1 code a | ensures: held | next: [C2]", `C2 code b | requires: other | ends: held | back: {C1: "again"} | next: [C3]`, "C3 code c | next: [C4]", "C4 code d | requires: held", "C5 code e | next: [C6]", "C6 code f | ends: held | next: [C4]"),
			"C5 → C6 → C4"},
		{"the first in the block", ty("code",
			"C1 code a | next: [C3, C2]", "C2 code b | next: [C4]", "C3 code c | next: [C4]", "C4 code d | requires: held | next: [C5]", "C5 code e | ensures: held"),
			"C1 → C2 → C4"},
		{"through a removed step", ty("code",
			"C1 code a | next: [C2]", "C2 code b | ensures: held | change: removed | next: [C3]", "C3 code c | requires: held | next: [C4]", "C4 code d | ensures: held"),
			"C1 → C2 → C3"},
	}
	for _, c := range cases {
		_, tr := parsed(t, c.src)
		var got []string
		for _, d := range tr.Divergences {
			if len(d.Route) > 0 {
				got = append(got, RouteText(d.Route))
			}
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// established takes away until nothing changes; its definition is by
// routes: a condition holds on entry to s when no route from a start of the
// lane, along next and back, comes to s without it. The two agree on random
// lanes. The routes are followed here with what holds on the way, one
// condition at a time.
func TestEstablishedIsAllRoutes(t *testing.T) {
	conds := []string{"a", "b", "c"}
	looped := 0
	for seed := int64(0); seed < 1000; seed++ {
		r := rand.New(rand.NewSource(seed))
		tr := Trace{Lanes: []string{"code"}}
		size := 2 + r.Intn(7)
		perm := r.Perm(size) // block order need not follow the flow
		id := func(i int) string { return fmt.Sprintf("C%d", i) }
		for _, i := range perm {
			n := TraceNode{ID: id(i), Lane: "code"}
			for j := range size {
				if j > i && r.Intn(3) == 0 {
					n.Next = append(n.Next, TraceEdge{To: id(j)})
				}
				if j <= i && r.Intn(6) == 0 {
					n.Back = append(n.Back, TraceEdge{To: id(j)})
				}
			}
			for _, c := range conds {
				if r.Intn(3) == 0 {
					n.Ensures = append(n.Ensures, c)
				}
				if r.Intn(5) == 0 {
					n.Ends = append(n.Ends, c)
				}
				if c == "a" && r.Intn(5) == 0 {
					n.Requires = append(n.Requires, c)
				}
			}
			if r.Intn(4) == 0 {
				n.Change = ChangeRemoved
			}
			tr.Nodes = append(tr.Nodes, n)
		}
		for _, c := range conds {
			tr.Conditions = append(tr.Conditions, Condition{Name: c})
		}
		in := established(&tr)
		straight := Trace{Lanes: tr.Lanes, Conditions: tr.Conditions, Nodes: slices.Clone(tr.Nodes)}
		for i := range straight.Nodes {
			straight.Nodes[i].Back = nil
		}
		without := established(&straight)
		for _, c := range conds {
			type at struct {
				node string
				has  bool
			}
			seen := map[at]bool{}
			var follow func(at)
			follow = func(a at) {
				if seen[a] {
					return
				}
				seen[a] = true
				n := tr.Node(a.node)
				if n.Live() {
					a.has = slices.Contains(n.Ensures, c) || a.has && !slices.Contains(n.Ends, c)
				}
				for _, e := range slices.Concat(n.Next, n.Back) {
					follow(at{e.To, a.has})
				}
			}
			for id := range starts(&tr) {
				follow(at{id, slices.Contains(assumed(&tr, "code"), c)})
			}
			for _, n := range tr.Nodes {
				holds := !seen[at{n.ID, false}]
				if in[n.ID][c] != holds {
					t.Fatalf("seed %d: %s at %s: the sets say %v", seed, c, n.ID, in[n.ID][c])
				}
				if holds && !without[n.ID][c] {
					t.Fatalf("seed %d: %s at %s holds only with the loops", seed, c, n.ID)
				}
				if !holds && without[n.ID][c] {
					looped++
				}
			}
		}
	}
	if looped < 100 {
		t.Errorf("a loop took a condition away only %d times", looped)
	}
}
