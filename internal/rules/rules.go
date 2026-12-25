// Package rules is the registry of every diagnostic kalka reports (spec
// 6.17): one declaration per rule, used by the checker, the app,
// `kalka check --explain` and the generated rule lists.
package rules

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Severity of a rule's diagnostics: what the reader does about one.
type Severity string

const (
	// Blocking: the file cannot be signed or merged safely, so publishing,
	// releasing and transfers refuse it.
	Blocking Severity = "blocking"
	// Error: the document says something wrong; Publish and Release ask
	// "anyway?" first.
	Error Severity = "error"
	// Warning: most likely a mistake; nothing asks.
	Warning Severity = "warning"
	// Unchecked: a rule could not run, because what it needs is not here;
	// the message says what is missing.
	Unchecked Severity = "unchecked"
	// Note: a fact about the document, not a problem.
	Note Severity = "note"
)

// Severities in the order lists show them.
var Severities = []Severity{Blocking, Error, Warning, Unchecked, Note}

// Problem reports whether diagnostics of this severity are problems:
// something to fix. Unchecked and notes are not.
func (s Severity) Problem() bool { return s == Blocking || s == Error || s == Warning }

// Trait is something a rule's diagnostics have in common that code decides
// by. Nothing is read from an id or a name.
type Trait uint8

const (
	// Lexical: a block is not written as the language wants, so the line, or
	// all of the block, is not read.
	Lexical Trait = 1 << iota
	// Invariants: the diagnostic is about an invariant, or about what
	// invariants are read from; kalka invariants shows it.
	Invariants
)

// Rule is one registered rule.
type Rule struct {
	ID       string   `json:"id"`
	Severity Severity `json:"severity"`
	// Traits are what all of the rule's diagnostics are.
	Traits Trait `json:"-"`
	// Title names the rule in a few words; Meaning says when it fires and
	// Why why it exists. Wrong and Right are short examples.
	Title   string `json:"title"`
	Meaning string `json:"meaning"`
	Why     string `json:"why"`
	Wrong   string `json:"wrong,omitempty"`
	Right   string `json:"right,omitempty"`
}

// Groups are the id letters, in the order the lists show them.
var Groups = []struct{ Letter, Name string }{
	{"F", "Frontmatter"},
	{"B", "The body and the review log"},
	{"S", "The kalka language"},
	{"T", "Trace blocks"},
	{"G", "Glossary"},
	{"I", "Invariants"},
	{"P", "Plan graph and goals"},
	{"D", "Domain tree"},
	{"A", "for blocks and adoption"},
	{"R", "References to other documents"},
}

var idRe = regexp.MustCompile(`^[FBSTGIPDAR][0-9]{3}$`)

var byID = map[string]*Rule{}

func init() {
	for i := range all {
		r := &all[i]
		if !idRe.MatchString(r.ID) {
			panic("rules: bad id " + r.ID)
		}
		if byID[r.ID] != nil {
			panic("rules: " + r.ID + " registered twice")
		}
		byID[r.ID] = r
	}
	sort.SliceStable(all, func(i, j int) bool { return less(all[i].ID, all[j].ID) })
}

// less orders ids by group, then number.
func less(a, b string) bool {
	ga, gb := groupIndex(a[:1]), groupIndex(b[:1])
	if ga != gb {
		return ga < gb
	}
	return a < b
}

func groupIndex(l string) int {
	for i, g := range Groups {
		if g.Letter == l {
			return i
		}
	}
	return len(Groups)
}

// Lookup returns the rule with this id.
func Lookup(id string) (Rule, bool) {
	r := byID[strings.ToUpper(id)]
	if r == nil {
		return Rule{}, false
	}
	return *r, true
}

// Must returns the rule with this id and panics for an unregistered one:
// emitting an id the registry does not know is a programming error.
func Must(id string) Rule {
	r, ok := byID[id]
	if !ok {
		panic("rules: unregistered rule " + id)
	}
	return *r
}

// All returns every rule, by group and number.
func All() []Rule { return append([]Rule(nil), all...) }

// Known reports whether the rule is registered.
func Known(id string) bool { return byID[id] != nil }

// Explain is what `kalka check --explain` prints.
func Explain(r Rule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s): %s\n\n%s\n\nWhy: %s\n", r.ID, r.Severity, r.Title, r.Meaning, r.Why)
	if r.Wrong != "" {
		fmt.Fprintf(&b, "\nWrong:\n%s\n", indent(r.Wrong))
	}
	if r.Right != "" {
		fmt.Fprintf(&b, "\nRight:\n%s\n", indent(r.Right))
	}
	return b.String()
}

func indent(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = "    " + l
	}
	return strings.Join(lines, "\n")
}

// SeverityTable is the table of severities the generated lists open with.
func SeverityTable() string {
	return "| Severity | What it means | kalka check exits |\n|---|---|---|\n" +
		"| `blocking` | The file cannot be signed or merged safely: publishing, releasing, transfers, a change of owner and splitting off a seed refuse it. | 1 |\n" +
		"| `error` | The document says something wrong. Publish and Release show it and ask \"anyway?\". | 1 |\n" +
		"| `warning` | Most likely a mistake. Nothing asks. | 2 (1 with `--strict`) |\n" +
		"| `unchecked` | A rule could not run because what it needs is not here; the message says what is missing. | 0 |\n" +
		"| `note` | A fact about the document, not a problem: shown with `--verbose` and in the app. | 0 |\n"
}

// Markdown is the rule list for docs/rules.md and the blueprint reference:
// one table per group.
func Markdown(heading string) string {
	var b strings.Builder
	for _, g := range Groups {
		var rs []Rule
		for _, r := range all {
			if r.ID[:1] == g.Letter {
				rs = append(rs, r)
			}
		}
		if len(rs) == 0 {
			continue
		}
		fmt.Fprintf(&b, "%s %s (%s)\n\n| Rule | Severity | What it means |\n|---|---|---|\n", heading, g.Name, g.Letter)
		for _, r := range rs {
			fmt.Fprintf(&b, "| `%s` | %s | **%s.** %s |\n", r.ID, r.Severity, r.Title, strings.ReplaceAll(r.Meaning, "|", `\|`))
		}
		b.WriteString("\n")
	}
	return b.String()
}
