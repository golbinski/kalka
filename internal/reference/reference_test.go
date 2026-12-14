package reference

import (
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

func TestShape(t *testing.T) {
	// Usable as an agent skill file: frontmatter with name and description.
	d, err := bp.Parse(Bytes())
	if err != nil || d.HasErrors() {
		t.Fatalf("parse: %v %v", err, d.Problems())
	}
	for _, k := range []string{"name", "description"} {
		if v, ok := d.Frontmatter().Get(k); !ok || v == "" {
			t.Fatalf("frontmatter %s missing", k)
		}
	}
	// The four sections, in order; goals, invariants and traces are
	// explained in parts of their own.
	var heads []string
	in := false
	for _, h := range d.Headings() {
		if h.Level == 2 {
			in = h.Text == "The sections"
		}
		if in && h.Level == 3 {
			heads = append(heads, h.Text)
		}
	}
	if want := "Scope,Critical sections,Operations,Deviation log"; strings.Join(heads, ",") != want {
		t.Fatalf("sections %v", heads)
	}
	if n := strings.Count(string(Bytes()), "*Why agents benefit:*"); n != 8 {
		t.Fatalf("%d rationales", n)
	}
}
