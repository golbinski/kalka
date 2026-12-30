package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
)

// kalka tests on the sample of the drop box (docs/tests.md), as a whole:
// design/blueprints/baseline-tests.md, B1 → B2 → B3.
func TestTestsCommand(t *testing.T) {
	file := filepath.Join("..", "..", "samples", "lending", "drop-box-returns.md")
	folder := filepath.Dir(file)
	code, out, errs := runCLI("tests", file, "--domain", folder)
	if want := `# Tests: Take returns at a drop box

The least to test, from the plan. Add what the implementation needs: edge cases, errors, limits.

## Plan, trace 1

### B1 → B2 (changed)

- Start: A member returns a copy at the drop box
- When: a member has a hold on the title
- End: The first member in the queue is told a copy is kept for them
- G1: The member with the first hold on a title knows the same day that a copy is kept for them
- Always ` + "`loans#I1`" + `: A copy is on at most one loan at a time

### B1 → B3 (changed)

- Start: A member returns a copy at the drop box
- When: nobody waits
- End: The copy goes back on the shelf
- Always ` + "`loans#I1`" + `: A copy is on at most one loan at a time

### The plan does not keep this

- step S4: unestablished told: not true on S1 → S3 → S4
`; code != exitOK || out != want {
		t.Errorf("exit %d %s\n%s", code, errs, out)
	}
	code, out, _ = runCLI("tests", file, "--domain", folder, "--json")
	var l check.TestList
	if err := json.Unmarshal([]byte(out), &l); err != nil || code != exitOK || len(l.Traces) != 1 || len(l.Traces[0].Tests) != 2 {
		t.Errorf("json %d %v %s", code, err, out)
	}
	_, out, _ = runCLI("tests", filepath.Join("..", "..", "samples", "grpc", "say-goodbye.md"))
	if !strings.HasSuffix(out, "### The plan does not keep this\n\n- step M6: unestablished held: not true on M1 → M3 → M4 → M5 → M6\n") {
		t.Error(out)
	}
	if code, _, _ = runCLI("tests"); code != exitUsage {
		t.Errorf("no file: %d", code)
	}
	if code, _, _ = runCLI("tests", "no-such.md"); code == exitOK {
		t.Error("a file that is not there")
	}
}
