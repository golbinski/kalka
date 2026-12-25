package check

import (
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The rules that mark a document's card in the graph: a block has errors.
// name-used-twice marks it too, by the diagnostic: TestNameTwiceMarksTheCard.
func TestMarksBlockRules(t *testing.T) {
	want := strings.Fields(`tab-in-block keyword-not-lowercase colon-after-keyword wrong-indentation header-incomplete attribute-without-item value-missing keyword-misplaced reference-with-spaces foreign-format comment-in-block keyword-repeated value-not-allowed name-invalid block-empty`)
	var got []string
	for _, r := range rules.All() {
		if marksBlock(bp.NewProblem(r.Name, 1, "")) {
			got = append(got, r.Name)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant %q", got, want)
	}
}

// A name two blocks give marks the card, as a block that is not read does.
func TestNameTwiceMarksTheCard(t *testing.T) {
	d, err := bp.Parse([]byte("# Fines\n\n```goals\ngoal G1: Fines are paid\n```\n\n```invariants\ninvariant G1: A fine is paid once\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	marked := 0
	for _, p := range Document(d, Options{}).Problems {
		if marksBlock(p) {
			marked++
		}
	}
	if marked != 1 {
		t.Errorf("%d diagnostics mark the card", marked)
	}
}
