// Package rules is the registry of every diagnostic kalka reports (spec
// 6.17): one declaration per rule, used by the checker, the app,
// `kalka check --explain` and the generated rule lists.
package rules

import (
	"fmt"
	"regexp"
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
	// Name says what is wrong, ID is short and exact: a category and a
	// number. Both name the rule; a reader always sees the name.
	Name     string   `json:"name"`
	ID       string   `json:"id"`
	Severity Severity `json:"severity"`
	// Traits are what all of the rule's diagnostics are.
	Traits Trait `json:"-"`
	// Meaning says when it fires and Why why it exists. Wrong and Right are
	// short examples.
	Meaning string `json:"meaning"`
	Why     string `json:"why"`
	Wrong   string `json:"wrong,omitempty"`
	Right   string `json:"right,omitempty"`
}

var idRe = regexp.MustCompile(`^(SYNTAX|MODEL|DOC)[0-9]{2}$`)

var (
	byName, byID = map[string]*Rule{}, map[string]*Rule{}
	order        = map[string]int{}
)

func init() {
	for i := range all {
		r := &all[i]
		if !idRe.MatchString(r.ID) {
			panic("rules: bad id " + r.ID)
		}
		if byName[r.Name] != nil || byID[r.ID] != nil {
			panic("rules: " + r.Name + " or " + r.ID + " registered twice")
		}
		byName[r.Name], byID[r.ID], order[r.Name] = r, r, i
	}
}

// Lookup returns the rule with this name or id, in any letter case.
func Lookup(s string) (Rule, bool) {
	r := byName[strings.ToLower(s)]
	if r == nil {
		r = byID[strings.ToUpper(s)]
	}
	if r == nil {
		return Rule{}, false
	}
	return *r, true
}

// Must returns the rule with this name and panics for an unregistered one:
// reporting a rule the registry does not know is a programming error.
func Must(name string) Rule {
	r, ok := byName[name]
	if !ok {
		panic("rules: unregistered rule " + name)
	}
	return *r
}

// All returns every rule, in the order of the ids: SYNTAX, MODEL, DOC.
func All() []Rule { return append([]Rule(nil), all...) }

// Order is the rule's place in All: how a block is written comes before what
// the plan says, and that before the document's own state.
func Order(name string) int { return order[name] }

// Known reports whether the rule is registered.
func Known(name string) bool { return byName[name] != nil }

// Explain is what `kalka check --explain` prints.
func Explain(r Rule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s), %s\n\n%s\n\nWhy: %s\n", r.Name, r.ID, r.Severity, r.Meaning, r.Why)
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
