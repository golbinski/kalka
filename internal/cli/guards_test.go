package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
)

// kalka invariants says who guards an invariant in every plan it read, and
// never "none" when it read no other.
//
// kalka: kalka.language#not-read-is-said
func TestInvariantsGuardedBy(t *testing.T) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	t.Chdir(t.TempDir())
	const block = "```invariants\ninvariant L1: One loan at a time\n\ninvariant L2: A loan ends\n```\n"
	step := func(id, text, more string) string {
		return "\n```trace\nlane code\nstep " + id + ": " + text + "\n  " + more + "\n```\n"
	}
	if err := os.Mkdir("plans", 0o755); err != nil {
		t.Fatal(err)
	}
	putFile(t, "loans.md", "---\nkalka_kind: domain\nkalka_domain: loans\n---\n\n# Loans\n\n"+block)
	putFile(t, "plans/lend.md", "---\nkalka_parent: loans\n---\n\n# Lend\n"+step("C1", "Lend it", "guards loans#L1")+step("C2", "Take it back", "guards loans#L1\n  change removed"))
	putFile(t, "alone.md", "# Alone\n\n"+block+step("C1", "Lend it", "guards L1"))

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"loans.md", "--domain", "."}, `L1  One loan at a time
    guarded by:
      plans/lend.md, trace 1 (Lend)
        C1  Lend it
      plans/lend.md, trace 2 (Lend)
        C2 (removed)  Take it back
L2  A loan ends
    guarded by: none
`},
		// No folder was named: the file's own was read, and there may be more.
		{[]string{"loans.md"}, `L1  One loan at a time
    guarded by:
      plans/lend.md, trace 1 (Lend)
        C1  Lend it
      plans/lend.md, trace 2 (Lend)
        C2 (removed)  Take it back
L2  A loan ends
    guarded by: no step in .; plans elsewhere were not read, name their folder with --domain
`},
		// Nobody looked: one file only.
		{[]string{"loans.md", "--domain", "loans.md"}, `L1  One loan at a time
    guarded by: no step here; other plans were not read, name their folder with --domain
L2  A loan ends
    guarded by: no step here; other plans were not read, name their folder with --domain
`},
		// Nothing can name an invariant of a plan with no kalka_id, so there
		// is nowhere else to look.
		{[]string{"alone.md"}, `L1  One loan at a time
    guarded by: C1
L2  A loan ends
    guarded by: none
    gaps: unguarded: no step of this plan guards it
`},
	} {
		_, out, _ := runCLI(append([]string{"invariants"}, c.args...)...)
		if !strings.HasPrefix(out, c.want) {
			t.Errorf("%v:\n%s\nwant\n%s", c.args, out, c.want)
		}
	}

	_, out, _ := runCLI("invariants", "loans.md", "--domain", ".", "--json")
	var r struct {
		Invariants []check.Row `json:"invariants"`
		PlansRead  bool        `json:"plans_read"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if g := r.Invariants[0].GuardedBy; !r.PlansRead || len(g) != 2 || g[0].Doc != "plans/lend.md" || g[0].Title != "Lend" || g[0].Text != "Lend it" || !g[1].Removed {
		t.Errorf("%s", out)
	}
	if strings.Contains(out, "referenced_by") {
		t.Error("two lists of the same steps")
	}
}
