package modelref

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

// The properties of docs/core-model.md, section 8, that are checked on the
// program itself, over random traces.

// read is what the program says of the document's last trace.
func read(t *testing.T, src string) (bp.Trace, []Record) {
	t.Helper()
	d, err := bp.Parse([]byte(src))
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	ts := d.Traces()
	if len(ts) == 0 {
		t.Fatalf("no trace\n%s", src)
	}
	divs := check.Divergences(d, check.Options{})
	var out []Record
	for _, v := range divs[len(ts)-1] {
		out = append(out, Record{Class: v.Class, Node: v.Node, Nodes: v.Nodes, Lane: v.Lane, Names: v.Names})
	}
	return ts[len(ts)-1], out
}

var about = regexp.MustCompile(`^lane (\S+) has no|steps of lane (\S+) fall|^condition (\S+) has no`)

// findings are the program's warnings and notes that the model defines.
func findings(tr bp.Trace) []Finding {
	seen := map[Finding]bool{}
	for _, e := range append(slices.Clone(tr.Warnings), tr.Notes...) {
		switch e.Code {
		case "T003", "T004", "T027":
			m := about.FindStringSubmatch(e.Message)
			seen[Finding{e.Code, strings.Join(m[1:], "")}] = true
		case "T007", "T012", "T019", "T021", "T024", "T028", "T029":
			seen[Finding{e.Code, e.Node}] = true
		}
	}
	return sorted(slices.Collect(maps.Keys(seen)))
}

func sorted(fs []Finding) []Finding {
	slices.SortFunc(fs, func(a, b Finding) int { return strings.Compare(a.Rule+a.On, b.Rule+b.On) })
	return fs
}

// K4: the program reports exactly the model's sets.
func compare(t *testing.T, tr Trace) (records []Record) {
	t.Helper()
	tr = inBlockOrder(tr)
	src := document(tr)
	got, divs := read(t, src)
	want := Errors(tr)
	var codes []string
	for _, e := range got.Errors {
		codes = append(codes, e.Code)
	}
	// The program leaves out errors that may only follow from another, such
	// as those of a step whose id is there twice.
	extra := slices.ContainsFunc(codes, func(c string) bool { return !slices.Contains(want, c) })
	if extra || (len(codes) == 0) != (len(want) == 0) {
		t.Fatalf("errors %v, the model has %v\n%s", codes, want, src)
	}
	if len(want) > 0 {
		return nil
	}
	if a, b := findings(got), sorted(Findings(tr)); !slices.Equal(a, b) {
		t.Fatalf("findings\n%v, the model has\n%v\n%s", a, b, src)
	}
	records = Divergences(tr)
	if !reflect.DeepEqual(divs, records) {
		t.Fatalf("divergences\n%v, the model has\n%v\n%s", divs, records, src)
	}
	return records
}

func TestProgramIsModel(t *testing.T) {
	t.Parallel()
	classes, rules := map[string]int{}, map[string]int{}
	for seed := range int64(seeds) {
		c := seeded(seed)
		tr := generate(c)
		if errs := Errors(tr); len(errs) > 0 {
			t.Fatalf("seed %d: the generator made %v", seed, errs)
		}
		for _, r := range compare(t, tr) {
			classes[r.Class]++
		}
		for _, f := range Findings(tr) {
			rules[f.Rule]++
		}
		bad := inBlockOrder(spoil(c, tr))
		for _, e := range Errors(bad) {
			rules[e]++
		}
		compare(t, bad)
	}
	if seeds < 3000 {
		return
	}
	// The random traces reach every class and every rule compared.
	for _, k := range strings.Fields("implementation-only unrealized merged expanded scattered reordered skipped unestablished dropped unguarded-change partly-reached") {
		if classes[k] < 20 {
			t.Errorf("%s: only %d records", k, classes[k])
		}
	}
	for _, k := range strings.Fields("T001 T002 T003 T004 T006 T007 T009 T012 T013 T015 T016 T017 T018 T019 T020 T021 T024 T027 T028 T029") {
		if rules[k] < 5 {
			t.Errorf("%s: only %d times", k, rules[k])
		}
	}
	t.Log(classes, rules)
}

// go test -fuzz FuzzProgramIsModel ./internal/blueprint/modelref
func FuzzProgramIsModel(f *testing.F) {
	for seed := range int64(20) {
		c := seeded(seed)
		b := make([]byte, 400)
		for i := range b {
			b[i] = byte(c(256))
		}
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		c := fromBytes(b)
		tr := generate(c)
		compare(t, tr)
		compare(t, spoil(c, tr))
	})
}

// K3: the result depends on the block alone: not on what is read before it,
// nor on when.
func TestContentAlone(t *testing.T) {
	t.Parallel()
	for seed := range int64(seeds / 10) {
		tr := inBlockOrder(generate(seeded(seed)))
		one, first := read(t, document(tr))
		other := strings.ReplaceAll(block(Trace{Lanes: []string{"lone"}, Steps: []Step{{ID: "z1", Lane: "lone"}}}), "s0", "z1")
		two, second := read(t, strings.Replace(document(tr), "```trace", other+"\nMore.\n\n```trace", 1))
		if !reflect.DeepEqual(first, second) || !slices.Equal(findings(one), findings(two)) {
			t.Fatalf("seed %d: %v, and after another trace %v", seed, first, second)
		}
		if _, again := read(t, document(tr)); !reflect.DeepEqual(first, again) {
			t.Fatalf("seed %d: %v, then %v", seed, first, again)
		}
	}
}

// K7: following a warning adds no finding of the kinds named.
func TestFollowingAWarning(t *testing.T) {
	t.Parallel()
	followed := 0
	for seed := range int64(seeds) {
		tr := inBlockOrder(generate(seeded(seed)))
		got, before := read(t, document(tr))
		same := clone(tr)
		var redundant []string
		for _, f := range findings(got) {
			i := slices.IndexFunc(same.Steps, func(s Step) bool { return s.ID == f.On })
			switch f.Rule {
			case "T012":
				same.Steps[i].Why = "a courtesy"
			case "T019", "T024":
				for j := range same.Steps[i].Next {
					same.Steps[i].Next[j].Label = "now"
				}
				for j := range same.Steps[i].Back {
					same.Steps[i].Back[j].Label = "again"
				}
			case "T021":
				redundant = append(redundant, f.On)
			}
		}
		if _, after := read(t, document(same)); !reflect.DeepEqual(before, after) {
			t.Fatalf("seed %d: a why and labels change\n%v to\n%v", seed, before, after)
		}
		for _, id := range redundant {
			for _, w := range got.Warnings {
				if w.Code != "T021" || w.Node != id {
					continue
				}
				link := strings.Fields(w.Message)[1]
				less := clone(tr)
				i := slices.IndexFunc(less.Steps, func(s Step) bool { return s.ID == id })
				less.Steps[i].Realizes = slices.DeleteFunc(less.Steps[i].Realizes, func(r string) bool { return r == link })
				if len(less.Steps[i].Realizes) == len(tr.Steps[i].Realizes) {
					t.Fatalf("no link %s in %q", link, w.Message)
				}
				followed++
				_, after := read(t, document(less))
				for _, r := range after {
					switch r.Class {
					case "skipped", "unrealized", "implementation-only":
						if !slices.ContainsFunc(before, func(o Record) bool {
							return o.Class == r.Class && o.Node == r.Node && o.Lane == r.Lane
						}) {
							t.Fatalf("seed %d: without %s to %s there is %v\n%s", seed, id, link, r, document(tr))
						}
					}
				}
			}
		}
	}
	if followed < seeds/30 {
		t.Errorf("only %d redundant links", followed)
	}
}

// K9: new names rename the result, and the order of next, back and guards
// lines does not show.
func TestNamesCarryNoMeaning(t *testing.T) {
	t.Parallel()
	for seed := range int64(seeds / 3) {
		c := seeded(seed)
		tr := inBlockOrder(generate(c))
		perm := make([]int, len(tr.Steps))
		for i := range perm {
			perm[i] = i
		}
		shuffle(c, perm)
		names := map[string]string{"c1": "held", "c2": "told", "x1": "xfree"}
		for i, s := range tr.Steps {
			names[s.ID] = fmt.Sprintf("Step-%d", perm[i])
		}
		rename := func(xs []string) []string {
			var out []string
			for _, x := range xs {
				if n, ok := names[x]; ok {
					x = n
				}
				out = append(out, x)
			}
			return out
		}
		named := clone(tr)
		for i := range named.Steps {
			s := &named.Steps[i]
			s.ID = names[s.ID]
			for _, es := range [][]Edge{s.Next, s.Back} {
				for j := range es {
					es[j].To = names[es[j].To]
				}
				shuffle(c, es)
			}
			shuffle(c, s.Guards)
			s.Realizes, s.Requires = rename(s.Realizes), rename(s.Requires)
			s.Ensures, s.Ends = rename(s.Ensures), rename(s.Ends)
		}
		_, before := read(t, document(tr))
		_, after := read(t, document(named))
		for i := range before {
			r := &before[i]
			r.Node = names[r.Node]
			r.Nodes, r.Names = rename(r.Nodes), rename(r.Names)
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("seed %d: renamed\n%v, want\n%v\n%s", seed, after, before, document(named))
		}
	}
}

func shuffle[E any](c chooser, xs []E) {
	for i := len(xs) - 1; i > 0; i-- {
		j := c(i + 1)
		xs[i], xs[j] = xs[j], xs[i]
	}
}

// K10: x- lines, unknown keywords and the contract keywords do not touch
// the classes of docs/trace.md, 5.2, nor partly-reached.
//
// kalka: kalka.language#grows-by-adding
func TestConservativeExtension(t *testing.T) {
	t.Parallel()
	for seed := range int64(seeds / 3) {
		tr := inBlockOrder(generate(seeded(seed)))
		plain := clone(tr)
		for i := range plain.Steps {
			s := &plain.Steps[i]
			s.Requires, s.Ensures, s.Ends, s.Changes = nil, nil, nil, nil
		}
		got, all := read(t, document(tr, "x-owner bob", "colour green"))
		if !got.Valid() {
			t.Fatalf("seed %d: %v", seed, got.Errors)
		}
		_, want := read(t, document(plain))
		graph := slices.DeleteFunc(all, func(r Record) bool {
			switch r.Class {
			case "unestablished", "dropped", "unguarded-change":
				return true
			}
			return false
		})
		if len(graph)+len(want) > 0 && !reflect.DeepEqual(graph, want) {
			t.Fatalf("seed %d: with the optional keywords\n%v, without\n%v", seed, graph, want)
		}
	}
}

// K16: loops only add findings. Without its back edges a trace has the
// records of its next edges alone; with them, each of those is still there,
// with at least the same steps, and only the classes that read routes have
// more.
func TestLoopsOnlyAdd(t *testing.T) {
	t.Parallel()
	added := map[string]int{}
	for seed := range int64(seeds) {
		tr := inBlockOrder(generate(seeded(seed)))
		straight := clone(tr)
		for i := range straight.Steps {
			straight.Steps[i].Back = nil
		}
		_, with := read(t, document(tr))
		_, without := read(t, document(straight))
		same := func(a, b Record) bool {
			return a.Class == b.Class && a.Node == b.Node && a.Lane == b.Lane && slices.Equal(a.Names, b.Names)
		}
		for _, r := range without {
			i := slices.IndexFunc(with, func(o Record) bool { return same(o, r) && (r.Class != "reordered" || slices.Equal(o.Nodes, r.Nodes)) })
			// The first step that reaches a goal and the starts and ends of
			// the lane are the same, so a record only gains steps.
			if i < 0 || slices.ContainsFunc(r.Nodes, func(n string) bool { return !slices.Contains(with[i].Nodes, n) }) {
				t.Fatalf("seed %d: the loops lose %v\n%s", seed, r, document(tr))
			}
		}
		for _, r := range with {
			if !slices.ContainsFunc(without, func(o Record) bool { return same(o, r) && slices.Equal(o.Nodes, r.Nodes) }) {
				if r.Class != "unestablished" && r.Class != "partly-reached" {
					t.Fatalf("seed %d: a loop changes %v\n%s", seed, r, document(tr))
				}
				added[r.Class]++
			}
		}
	}
	if seeds >= 3000 && (added["unestablished"] < 20 || added["partly-reached"] < 5) {
		t.Errorf("loops added only %v", added)
	}
}

// K2: a trace at the limits, 40 steps in 5 lanes with every pair that may
// be linked, is read and compared in little time.
func BenchmarkAtLimits(b *testing.B) {
	t := Trace{Lanes: []string{"business", "service", "code", "store", "ops"}}
	for i := range 40 {
		s := Step{ID: fmt.Sprintf("s%d", i), Lane: t.Lanes[i/8], Requires: []string{"c1"}, Ensures: []string{"c2"}, Changes: []string{"copy"}}
		for j := range 40 {
			switch {
			case j/8 == i/8 && j > i:
				s.Next = append(s.Next, Edge{To: fmt.Sprintf("s%d", j)})
			case j/8 < i/8:
				s.Realizes = append(s.Realizes, fmt.Sprintf("s%d", j))
			}
		}
		t.Steps = append(t.Steps, s)
	}
	src := []byte(document(t))
	for b.Loop() {
		d, err := bp.Parse(src)
		if err != nil || len(d.Traces()) != 1 || !d.Traces()[0].Valid() {
			b.Fatal(err, d.Traces()[0].Errors)
		}
		check.Divergences(d, check.Options{})
	}
}
