package main

import (
	"os"
	"strings"
	"testing"
)

// Every command states its scope and its expected answer, and
// a share of them keeps the predicates and drops the other commands.
func TestCommands(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range []string{"props.als", "release.als", "session.als"} {
		b, err := os.ReadFile("../../formal/alloy/" + f)
		if err != nil {
			t.Fatal(err)
		}
		testCommands(t, f, string(b), seen)
	}
}

func testCommands(t *testing.T, file, src string, seen map[string]bool) {
	cs, err := commands(file, src)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count("\n"+src, "\nrun ") + strings.Count("\n"+src, "\ncheck "); n != len(cs) || n == 0 {
		t.Fatalf("%d commands read of %d", len(cs), n)
	}
	for _, c := range cs {
		if seen[c.name] {
			t.Errorf("%s is there twice", c.name)
		}
		seen[c.name] = true
		if (c.kind == "check") != (c.expect == "UNSAT") && !strings.HasSuffix(c.name, "_alone") {
			t.Errorf("%s %s expects %s", c.kind, c.name, c.expect)
		}
	}
	got := only(src, cs[1:2])
	if !strings.Contains(got, "\n"+cs[1].kind+" "+cs[1].name+" ") || strings.Contains(got, " "+cs[0].name+" ") ||
		!strings.Contains(got, "\npred ") || strings.Contains(got, " expect ") {
		t.Errorf("a share of one command:\n%s", got)
	}
	if left, err := commands(file, got); err == nil {
		t.Errorf("a share still states answers: %v", left)
	}
}

func TestAnswer(t *testing.T) {
	for line, want := range map[string]string{
		"07. run   K5_next_to_itself_alone            0       UNSAT": "K5_next_to_itself_alone UNSAT",
		"00. check K11                      0    1/1     SAT":        "K11 SAT",
		"[main] ERROR alloy - SAT":                                   "",
	} {
		got := ""
		if m := answer.FindStringSubmatch(line); m != nil {
			got = m[1] + " " + m[2]
		}
		if got != want {
			t.Errorf("%q: %q, want %q", line, got, want)
		}
	}
}
