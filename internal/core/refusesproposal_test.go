package core

import (
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The rules that refuse a direct proposal, as its text cannot be read.
// name-used-twice does for an item, by the diagnostic: TestAdoption.
func TestRefusesProposalRules(t *testing.T) {
	want := strings.Fields(`tab-in-block keyword-not-lowercase colon-after-keyword wrong-indentation header-incomplete attribute-without-item value-missing keyword-misplaced reference-with-spaces foreign-format comment-in-block keyword-repeated value-not-allowed name-invalid block-empty for-misplaced`)
	var got []string
	for _, r := range rules.All() {
		if refusesProposal(bp.NewProblem(r.Name, 1, "")) {
			got = append(got, r.Name)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant %q", got, want)
	}
}
