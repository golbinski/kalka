package check

import (
	"fmt"
	"io"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// Printed writes what was found as lines of kalka check (spec 12.4) and
// counts them.
type Printed struct {
	problems               map[bp.Severity]int
	divergences, questions int
}

// PrintProblem writes one diagnostic as a line: where, the severity, the
// rule's name and id, and the message.
func PrintProblem(w io.Writer, file string, p bp.Problem) {
	at := file
	switch {
	case p.Line > 0 && p.Column > 0:
		at = fmt.Sprintf("%s:%d:%d", file, p.Line, p.Column)
	case p.Line > 0:
		at = fmt.Sprintf("%s:%d", file, p.Line)
	}
	fmt.Fprintf(w, "%s: %s: %s: %s\n", at, p.Severity, p.RuleText(), p.Message)
}

// Problem writes and counts a diagnostic.
func (c *Printed) Problem(w io.Writer, file string, p bp.Problem) {
	if c.problems == nil {
		c.problems = map[bp.Severity]int{}
	}
	c.problems[p.Severity]++
	PrintProblem(w, file, p)
}

// Divergence writes and counts a divergence of a trace, on its step's line.
func (c *Printed) Divergence(w io.Writer, file string, line int, d bp.Divergence) {
	word := "divergence"
	if d.Question() {
		word = "question"
		c.questions++
	} else {
		c.divergences++
	}
	fmt.Fprintf(w, "%s:%d: %s: step %s: %s\n", file, line, word, d.Node, d.Text())
	if d.Statement != "" {
		fmt.Fprintf(w, "  %s: %s\n", d.Names[0], d.Statement)
	}
}

// Counts says how much was written, "1 error, 2 warnings", or "".
func (c Printed) Counts() string {
	var parts []string
	add := func(n int, one, many string) {
		if n == 1 {
			many = one
		}
		if n > 0 {
			parts = append(parts, fmt.Sprint(n, " ", many))
		}
	}
	add(c.problems[bp.Blocking], "blocking", "blocking")
	add(c.problems[bp.Error], "error", "errors")
	add(c.problems[bp.Warning], "warning", "warnings")
	add(c.problems[bp.Unchecked], "unchecked", "unchecked")
	add(c.divergences, "divergence", "divergences")
	add(c.questions, "question", "questions")
	add(c.problems[bp.Note], "note", "notes")
	return strings.Join(parts, ", ")
}
