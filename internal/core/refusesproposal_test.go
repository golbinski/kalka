package core

import (
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The rules that refuse a direct proposal, as its text cannot be read.
func TestRefusesProposalRules(t *testing.T) {
	want := strings.Fields(`S001 S002 S003 S004 S005 S006 S007 S008 S009 S010 S011 S014 S015 S016 S017 S018 A001`)
	var got []string
	for _, r := range rules.All() {
		if refusesProposal(bp.NewProblem(r.ID, 1, "")) {
			got = append(got, r.ID)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant %q", got, want)
	}
}
