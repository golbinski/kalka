package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules"
)

// The rules whose diagnostics kalka invariants shows.
// Three more rules cover other things too: TestInvariantsShowsItsOwn.
func TestInvariantsRules(t *testing.T) {
	want := strings.Fields(`unknown-invariant invariant-unguarded invariant-gone-in-newer inherited-item-redefined`)
	var got []string
	for _, r := range rules.All() {
		if bp.NewProblem(r.Name, 1, "").Is(rules.Invariants) {
			got = append(got, r.Name)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant %q", got, want)
	}
}

// A long text, too many of a kind and a missing domain version are each one
// mistake with several places; kalka invariants shows those of invariants.
func TestInvariantsShowsItsOwn(t *testing.T) {
	long := strings.Repeat("the copy is on the shelf ", 20)
	var terms, invs strings.Builder
	for i := range bp.MaxGlossaryTerms + 1 {
		fmt.Fprintf(&terms, "term word%d: one of many\n", i)
	}
	for i := range bp.MaxInvariants + 1 {
		fmt.Fprintf(&invs, "invariant I%d: rule %d holds\n", i, i)
	}
	dir := t.TempDir()
	loans := filepath.Join(dir, "loans.md")
	os.WriteFile(loans, []byte("---\nkalka_kind: domain\nkalka_domain: library.loans\nkalka_parent: lending/library@v3\nkalka_team: lending\nkalka_version: 1\n---\n# Loans\n"), 0o644)
	file := filepath.Join(dir, "plan.md")
	os.WriteFile(file, []byte("---\nkalka_parent: [lending/library.loans@v1, lending/returns@v1]\n---\n# Returns\n\n"+
		"```glossary\nterm crate: "+long+"\n"+terms.String()+"```\n\n"+
		"```invariants\ninvariant L1: "+long+"\n"+invs.String()+"```\n\n"+
		"## Plan\n\n```trace\nlane business\nstep B1: "+long+"\n```\n"), 0o644)
	_, all, _ := runCLI("check", "--domain", loans, file)
	_, out, _ := runCLI("invariants", "--domain", loans, file)
	for text, shown := range map[string]bool{
		"the text has ": false, "the definition is longer": false, "the statement has ": true,
		"terms; at most": false, "invariants; at most": true,
		"on the path of": false, "no document of domain lending/returns": true,
	} {
		if !strings.Contains(all, text) {
			t.Errorf("kalka check does not say %q", text)
		}
		if strings.Contains(out, text) != shown {
			t.Errorf("%q shown: %v, want %v", text, !shown, shown)
		}
	}
}
