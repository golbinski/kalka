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
		if len(d.Names) == 0 {
			continue
		}
		s := d.Class + ":" + d.Node + "[" + strings.Join(d.Nodes, ",") + "]"
		if d.Lane != "" {
			s += "@" + d.Lane
		}
		out = append(out, s+"="+strings.Join(d.Names, ","))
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
		// back takes no part, so a loop does not carry it round.
		{"back ignored", ty("code",
			"C1 code a | requires: held | next: [C2]", `C2 code b | ensures: held | back: {C1: "while copies remain"}`),
			[]string{"unestablished:C1[C1]=held"}},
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
		// A goal one arm reaches; routes through removed steps count.
		{"partly reached", ty("business",
			"B1 business a | requires: queued | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c | next: [B4]", "B4 business d"),
			[]string{"partly-reached:B2[B4]=G1"}},
		{"reached before the branch", ty("business",
			"B1 business a | requires: queued | realizes: G1 | next: [B2, B3]", "B2 business b", "B3 business c"), nil},
		{"reached on each arm", ty("business",
			"B1 business a | requires: queued | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c | realizes: G1"), nil},
		{"through a removed step", ty("business",
			"B1 business a | requires: queued | next: [B2, B3]", "B2 business b | realizes: G1 | next: [B4]", "B3 business c | realizes: G1 | change: removed | next: [B4]", "B4 business d"),
			[]string{"partly-reached:B2[B4]=G1"}},
		// It reads the flow and the goals, so it needs no contract keyword.
		{"partly reached without contracts", ty("business",
			"B1 business a | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c"),
			[]string{"partly-reached:B2[B3]=G1"}},
		{"the order", ty("business, code",
			"B1 business a | ensures: [held, told] | next: [B2, B3]", "B2 business b | realizes: G1", "B3 business c",
			"C1 code x | realizes: [B1] | ensures: held | next: [C3]", "C2 code y | realizes: [B2] | next: [C3]", "C3 code z | realizes: [B3] | requires: held"),
			[]string{"unestablished:C3[C2]=held", "dropped:B1[C1]@code=told", "partly-reached:B2[B3]=G1"}},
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

func TestAssumptions(t *testing.T) {
	_, tr := parsed(t, ty("business, code",
		"B1 business a | requires: [queued, open] | ensures: open | next: [B2]", "B2 business b | requires: known",
		"C1 code x | realizes: [B1] | requires: queued | ensures: open | change: removed | next: [C2]", "C2 code y | realizes: [B2] | requires: open"))
	want := []Assumption{{"business", []string{"queued", "known"}}, {"code", []string{"open"}}}
	if !reflect.DeepEqual(tr.Assumes, want) {
		t.Fatalf("assumes %+v", tr.Assumes)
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
		{"returned", "the loan is closed", "B1", 12},
		{"queued", strings.Repeat("a", 101), "B2", 17},
		{"told", "", "B2", 19},
	}
	if !reflect.DeepEqual(tr.Conditions, want) {
		t.Fatalf("conditions %+v", tr.Conditions)
	}
	n := tr.Node("B2")
	if !slices.Equal(n.Requires, []string{"returned", "queued"}) || !slices.Equal(n.Ensures, []string{"returned", "told"}) || !slices.Equal(n.Changes, []string{"queue head"}) {
		t.Fatalf("step %+v", n)
	}
	if got := strings.Join(tcodes(tr.Warnings), " "); got != "T025 T011 T014 T028 T014 T024" {
		t.Fatalf("warnings %s: %+v", got, tr.Warnings)
	}
	if got := strings.Join(tcodes(tr.Notes), " "); got != "T027" {
		t.Fatalf("notes %s", got)
	}
	// Notes are diagnostics of severity note: they fail no check.
	for _, p := range d.Problems() {
		if p.Rule == "T027" && p.Severity != Note {
			t.Errorf("%s is %s", p.Rule, p.Severity)
		}
	}
}

func TestContractLexis(t *testing.T) {
	for _, c := range []struct{ line, code string }{
		{"requires", "S007"},
		{"requires returned:", "S007"},
		{"requires the loan is closed", "S009"},
		{"ensures 1st: the loan is closed", "S016"},
		{"ensures: returned", "S003"},
		{"changes", "S007"},
		{"change loan", "S015"},
	} {
		tr := traceDoc(t, block("lane business\nstep B1: A member returns a copy\n  "+c.line+"\n")).Traces()[0]
		if tr.Valid() || tr.Errors[0].Code != c.code {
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
		if p.Rule == "S018" {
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

// established is a single pass; its definition is by paths: a condition
// holds on entry to s when every route from a start of the lane to s
// passes a live step that ensures it. The two agree on random lanes.
func TestEstablishedIsAllPaths(t *testing.T) {
	conds := []string{"a", "b", "c"}
	for seed := int64(0); seed < 400; seed++ {
		r := rand.New(rand.NewSource(seed))
		tr := Trace{Lanes: []string{"code"}}
		size := 2 + r.Intn(7)
		perm := r.Perm(size) // block order need not follow the flow
		id := func(i int) string { return fmt.Sprintf("C%d", i) }
		for _, i := range perm {
			n := TraceNode{ID: id(i), Lane: "code"}
			for j := i + 1; j < size; j++ {
				if r.Intn(3) == 0 {
					n.Next = append(n.Next, TraceEdge{To: id(j)})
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
		preds := predecessors(&tr)
		// holds: on every route from a start to s, c is assumed or a live
		// step ensures it, and no live step after that ends it.
		var holds func(s, c string) bool
		holds = func(s, c string) bool {
			if len(preds[s]) == 0 {
				return slices.Contains(assumed(&tr, "code"), c)
			}
			for _, p := range preds[s] {
				n := tr.Node(p)
				switch {
				case n.Live() && slices.Contains(n.Ensures, c):
				case n.Live() && slices.Contains(n.Ends, c), !holds(p, c):
					return false
				}
			}
			return true
		}
		in := established(&tr)
		for _, n := range tr.Nodes {
			for _, c := range conds {
				if in[n.ID][c] != holds(n.ID, c) {
					t.Fatalf("seed %d: %s at %s: one pass says %v", seed, c, n.ID, in[n.ID][c])
				}
			}
		}
	}
}
