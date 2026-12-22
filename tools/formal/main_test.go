package main

import (
	"os"
	"strings"
	"testing"
)

// Every command of props.als states its scope and its expected answer, and
// a share of them keeps the predicates and drops the other commands.
func TestCommands(t *testing.T) {
	b, err := os.ReadFile("../../formal/alloy/props.als")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	cs, err := commands(src)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count("\n"+src, "\nrun ") + strings.Count("\n"+src, "\ncheck "); n != len(cs) || n == 0 {
		t.Fatalf("%d commands read of %d", len(cs), n)
	}
	seen := map[string]bool{}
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
	if !strings.Contains(got, "\nrun "+cs[1].name+" ") || strings.Contains(got, "\nrun "+cs[0].name+" ") ||
		!strings.Contains(got, "\npred valid ") || strings.Contains(got, " expect ") {
		t.Errorf("a share of one command:\n%s", got)
	}
	if left, err := commands(got); err == nil {
		t.Errorf("a share still states answers: %v", left)
	}
}

func TestAnswer(t *testing.T) {
	for line, want := range map[string]string{
		"07. run   K5_T016_alone            0       UNSAT":    "K5_T016_alone UNSAT",
		"00. check K11                      0    1/1     SAT": "K11 SAT",
		"[main] ERROR alloy - SAT":                            "",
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
