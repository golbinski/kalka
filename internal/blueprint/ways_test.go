package blueprint

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func waysOf(t *Trace) []string {
	var out []string
	for _, w := range t.Ways() {
		out = append(out, RouteText(w))
	}
	return out
}

func TestWays(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"one step", ty("code", "A1 code a"), []string{"A1"}},
		{"two starts", ty("code", "A1 code a | next: [A3]", "A2 code b | next: [A3]", "A3 code c"), []string{"A1 → A3", "A2 → A3"}},
		{"the first lane only", ty("business, code", "B1 business a", "C1 code x | realizes: [B1] | next: [C2, C3]", "C2 code y", "C3 code z"), []string{"B1"}},
		{"a loop", ty("code", "A1 code a | next: [A2]", `A2 code b | back: {A1: "again"} | next: [A3]`, "A3 code c"),
			[]string{"A1 → A2 → A3", "A1 → A2 → back A1"}},
		{"a loop on one step", ty("code", `A1 code a | back: {A1: "again"}`), []string{"A1 → back A1"}},
		// Nothing but the loop: the route stops with its back.
		{"a loop with no end", ty("code", "A1 code a | next: [A2]", "A2 code b | next: [A3]", `A3 code c | back: {A1: "again"}`),
			[]string{"A1 → A2 → A3 → back A1"}},
		{"an end before a loop", ty("code", "A1 code a | next: [A2]", "A2 code b | next: [A3, A4]", `A3 code c | back: {A1: "again"}`, "A4 code d | next: [A5]", "A5 code e"),
			[]string{"A1 → A2 → A4 → A5", "A1 → A2 → A3 → back A1"}},
		// Both ways to A4 are as long: A2 comes first in the block.
		{"ways as long", ty("code", "A1 code a | next: [A3, A2]", "A2 code b | next: [A4]", "A3 code c | next: [A4]", "A4 code d | next: [A5, A6]", "A5 code e", "A6 code f"),
			[]string{"A1 → A3 → A4 → A5", "A1 → A2 → A4 → A6"}},
		{"removed steps stay in the flow", ty("code", "A1 code a | change: removed | next: [A2]", "A2 code b | next: [A3]", "A3 code c | change: removed"),
			[]string{"A1 → A2 → A3"}},
		{"no live step", ty("code", "A1 code a | next: [A2, A3]", "A2 code b", "A3 code c", "A4 code d | change: removed"),
			[]string{"A1 → A2", "A1 → A3"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, tr := parsed(t, c.src)
			if got := waysOf(&tr); !slices.Equal(got, c.want) {
				t.Errorf("\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

// Forty branches one after another have 2^40 routes. All arrows are on 41.
func TestWaysOfManyBranches(t *testing.T) {
	tr := Trace{Lanes: []string{"code"}}
	add := func(id string, next ...string) {
		n := TraceNode{ID: id, Lane: "code", Text: id}
		for _, to := range next {
			n.Next = append(n.Next, TraceEdge{To: to})
		}
		tr.Nodes = append(tr.Nodes, n)
	}
	for i := range 40 {
		at := func(s string, i int) string { return fmt.Sprint(s, i) }
		add(at("a", i), at("b", i), at("c", i))
		add(at("b", i), at("a", i+1))
		add(at("c", i), at("a", i+1))
	}
	add("a40")
	ways := tr.Ways()
	if len(ways) == 0 || len(ways) > 41 {
		t.Errorf("%d routes", len(ways))
	}
	used := map[string]bool{}
	for _, w := range ways {
		for i := 1; i < len(w); i++ {
			used[w[i-1].Step+w[i].Step] = true
		}
	}
	if len(used) != 160 {
		t.Errorf("%d of 160 arrows are on a route", len(used))
	}
}

// How many tests the samples get.
func TestWaysOfSamples(t *testing.T) {
	want := map[string]int{"grpc": 18, "tanstack-query": 18, "quickfixj": 11, "seastar": 17, "beads": 5, "conan": 5, "hermes-agent": 5, "certmagic": 6, "lending": 4, "library": 2}
	for dir, n := range want {
		files, _ := filepath.Glob(filepath.Join("..", "..", "samples", dir, "*.md"))
		got := 0
		for _, f := range files {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			d, err := Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			for _, tr := range d.Traces() {
				ways := waysOf(&tr)
				got += len(ways)
				if strings.HasSuffix(f, "try-a-call-again.md") && len(ways) != 4 {
					t.Errorf("%s: %q", f, ways)
				}
			}
		}
		if got != n {
			t.Errorf("%s has %d, want %d", dir, got, n)
		}
	}
}
