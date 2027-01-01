package cli

import (
	"strings"
	"testing"
)

// In a project folder nothing is pending: a rule goes into the domain with
// the code. Where it comes from is read from the for blocks.
//
// kalka: kalka.documents#pending-from-the-log
func TestInvariantsFromPlans(t *testing.T) {
	plan := func(title, keys, id, rule string) string {
		return "---\nkalka_parent: loans\n" + keys + "---\n\n# " + title + "\n\n```invariants\nfor loans\n\ninvariant " + id + ": " + rule + "\n```\n"
	}
	dir := nearFiles(t, map[string]string{
		"loans.md":         "---\nkalka_kind: domain\nkalka_domain: loans\n---\n\n# Loans\n\n```invariants\ninvariant L1: One loan at a time\n\ninvariant L2: A loan ends\n```\n",
		"plans/b-first.md": plan("First", "kalka_implemented: 2026-11-02T10:00:00Z\n", "L1", "One loan at a time"),
		"plans/a-later.md": plan("Later", "kalka_implemented: 2026-12-02T10:00:00Z\n", "L1", "One loan at a time"),
		"plans/open.md":    plan("Open", "", "L2", "A loan ends"),
		"plans/other.md":   plan("Other text", "", "L2", "A loan ends some day"),
	})
	t.Chdir(dir)
	_, out, _ := runCLI("invariants", "loans.md", "--domain", ".")
	want := `L1  One loan at a time
    from:
      “First”, implemented 2026-11-02 (plans/b-first.md)
      “Later”, implemented 2026-12-02 (plans/a-later.md)
    guarded by: none
L2  A loan ends
    from:
      “Open”, not implemented (plans/open.md)
    would be changed by:
      plans/other.md
        A loan ends some day
    guarded by: none
`
	if !strings.HasPrefix(out, want) || strings.Contains(out, "pending") {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
