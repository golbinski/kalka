package check_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
)

func testsOf(t *testing.T, front, body string) check.TestList {
	t.Helper()
	return check.Tests(parsed(t, front, body), check.Options{})
}

func TestTests(t *testing.T) {
	after := func(l check.TestList) string {
		_, s, _ := strings.Cut(l.Markdown(), "limits.\n")
		return s
	}
	for _, c := range []struct{ name, body, want string }{
		{"a loop, two goals, a change two lanes below",
			fenced("goals", "goal G1: It ends well\ngoal G2: It is tried again\n") + fenced("invariants", "invariant N1: Once only\ninvariant N2: Never twice\n") +
				fenced("trace", "lane business\nstep A1: Send\n  realizes G2\n  next A2: it fails\n  next A3: it works\nstep A2: Pause\n  back A1: the pause is over\nstep A3: Tell\n  realizes G1\n  guards N1\n"+
					"lane service\nstep S1: Wait\n  realizes A2\n  guards N1\nlane code\nstep C1: Sleep\n  realizes S1\n  guards N2\n  change removed\nstep C2: Nap\n  realizes S1\n  guards N2\n"),
			`
### A1 → A2 → back A1 (changed)

- Start: Send
- When: it fails; the pause is over
- End: Pause, then again from A1: Send
- G2: It is tried again
- Always ` + "`N1`" + `: Once only
- Always ` + "`N2`" + `: Never twice

### A1 → A3

- Start: Send
- When: it works
- End: Tell
- G2: It is tried again
- G1: It ends well
- Always ` + "`N1`" + `: Once only
`},
		{"removed at both ends and in the middle",
			fenced("goals", "goal G1: Gone\n") + fenced("trace", "lane code\nstep A1: Old start\n  realizes G1\n  change removed\n  next A2\nstep A2: Start\n  next A3\nstep A3: Old middle\n  change removed\n  next A4\nstep A4: End\n  next A5\nstep A5: Old end\n  change removed\n"),
			"\n### A1 → A2 → A3 → A4 → A5 (changed)\n\n- Start: Start\n- End: End\n"},
		{"nothing is left", fenced("trace", "lane code\nstep A1: Old\n  change removed\n"),
			"\nNothing to test: the plan removes every step of the first lane.\n"},
		{"a block with errors", fenced("trace", "lane code\nstep A1: One\n  next A9\n"),
			"\nSkipped: the block has errors. Run `kalka check`.\n"},
		{"what the plan does not keep", fenced("trace", "lane business\nstep B1: Do\nlane code\nstep C1: One\n  realizes B1\n  next C2\n  next C3\nstep C2: Two\n  realizes B1\n  ensures held: it is held\n  next C3\nstep C3: Three\n  realizes B1\n  requires held\n"),
			"\n### B1\n\n- Start: Do\n- End: Do\n\n### The plan does not keep this\n\n- step C3: unestablished held: not true on C1 → C3\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got, _ := strings.Cut(after(testsOf(t, "", c.body)), "trace 1\n")
			if got == "" {
				_, got, _ = strings.Cut(after(testsOf(t, "", c.body)), "Trace 1\n")
			}
			if got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
	if got := testsOf(t, "", "Only prose.\n").Markdown(); !strings.HasSuffix(got, "\n\nThere is no trace, so there is nothing to test.\n") {
		t.Error(got)
	}
}

// What is not here is said, at the top and in place of the text.
//
// kalka: kalka.language#not-read-is-said
func TestTestsNotHere(t *testing.T) {
	l := testsOf(t, "kalka_parent: lending/loans@v1\n", fenced("trace", "lane code\nstep A1: Lend\n  guards loans#L1\n"))
	if got := l.Markdown(); !strings.Contains(got, "limits.\n\n- Not here: domain version lending/loans@v1.\n\n## ") || !strings.Contains(got, "- Always `loans#L1`: not here\n") {
		t.Error(got)
	}
	h := contractHeld(t)
	l = check.Tests(parsed(t, "kalka_parent: lending/loans@v1\n", fenced("trace", "lane code\nstep A1: Lend\n  guards loans#L1\n")), h.options())
	if got := l.Markdown(); strings.Contains(got, "ot here") || !strings.Contains(got, "- Always `loans#L1`: A copy is on at most one loan") {
		t.Error(got)
	}
}

// The JSON has all the text says: printed again from the JSON, it is the same.
//
// kalka: kalka.language#same-answer
func TestTestsJSON(t *testing.T) {
	l := testsOf(t, "kalka_parent: lending/loans@v1\n", fenced("goals", "goal G1: Well\n")+
		fenced("trace", "lane code\nstep A1: One\n  next A2: yes\n  next A3: no\nstep A2: Two\n  ensures held: it is held\n  next A3\nstep A3: Three\n  requires held\n  realizes G1\n  guards loans#L1\n  change new\n"))
	b, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	var again check.TestList
	if err := json.Unmarshal(b, &again); err != nil || again.Markdown() != l.Markdown() {
		t.Errorf("%v\n%s\n%s", err, again.Markdown(), l.Markdown())
	}
	if strings.Contains(string(b), "null") {
		t.Errorf("an empty list is a list: %s", b)
	}
}
