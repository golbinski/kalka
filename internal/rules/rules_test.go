package rules

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite docs/rules.md and the rule list in BLUEPRINT-REFERENCE.md")

// constants are the names of names.go: the constant of each rule.
func constants(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("names.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\t(\w+)\s*= "([a-z-]+)"$`).FindAllStringSubmatch(string(raw), -1) {
		out[m[1]] = m[2]
	}
	return out
}

// Every rule is reported somewhere, by its constant: a name in a string
// would compile when misspelt (spec 6.17).
func TestRegistryMatchesCode(t *testing.T) {
	names := constants(t)
	if len(names) != len(All()) {
		t.Errorf("%d constants for %d rules", len(names), len(All()))
	}
	reported := map[string]bool{}
	used, literal := regexp.MustCompile(`\brules\.([A-Z]\w+)`), regexp.MustCompile(`(?:NewProblem|problem|Problem|fail|warn|note|fix|TraceError)\("([a-z-]+)"|\.Rule [!=]= "([a-z-]+)"`)
	root := filepath.Join("..", "..")
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "rules" || d.Name() == "modelref" || d.Name() == "ui" || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, m := range used.FindAllStringSubmatch(string(raw), -1) {
				reported[names[m[1]]] = true
			}
			for _, m := range literal.FindAllStringSubmatch(string(raw), -1) {
				t.Errorf("%s: %s: a rule in a string; use its constant", p, m[0])
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for c, n := range names {
		if !Known(n) {
			t.Errorf("%s = %q is no rule", c, n)
		}
	}
	for _, r := range All() {
		if !reported[r.Name] {
			t.Errorf("%s is registered but nothing reports it", r.Name)
		}
	}
}

// The categories are where the fix is: only the state of the document
// itself can make it unsafe to sign.
func TestBlockingIsAboutTheDocument(t *testing.T) {
	for _, r := range All() {
		if r.Severity == Blocking && !strings.HasPrefix(r.ID, "DOC") {
			t.Errorf("%s (%s) is blocking and not in DOC", r.Name, r.ID)
		}
	}
}

// Ids count on within a category, and names say what is wrong in words of
// small letters.
func TestIDsAndNames(t *testing.T) {
	n := map[string]int{}
	for _, r := range All() {
		cat := strings.TrimRight(r.ID, "0123456789")
		n[cat]++
		if r.ID != fmt.Sprintf("%s%02d", cat, n[cat]) {
			t.Errorf("%s: %s is not the next id", r.Name, r.ID)
		}
		if !regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`).MatchString(r.Name) {
			t.Errorf("name %q", r.Name)
		}
	}
}

// Every rule explains itself: --explain prints a meaning, a reason and a wrong and a right example.
//
// kalka: kalka.language#fix-named
func TestEveryRuleExplains(t *testing.T) {
	for _, r := range All() {
		if r.Meaning == "" || r.Why == "" || r.Wrong == "" || r.Right == "" {
			t.Errorf("%s is missing a meaning, reason or example", r.Name)
		}
		if !slices.Contains(Severities, r.Severity) {
			t.Errorf("%s: severity %q", r.Name, r.Severity)
		}
		x := Explain(r)
		for _, part := range []string{r.Name, r.ID, "Why:", "Wrong:", "Right:"} {
			if !strings.Contains(x, part) {
				t.Errorf("%s: explanation lacks %q", r.Name, part)
			}
		}
	}
}

// categories are the parts of the lists: the question each answers, and its
// topics, each by its first rule. Topics are for the reader of a list; the
// program does not know them.
var categories = []struct {
	id, question string
	topics       []struct{ first, name string }
}{
	{"SYNTAX", "Is the block **written** the way the language wants? The language is in [language.md](language.md).", []struct{ first, name string }{
		{ForeignFormat, "Lines and keywords"},
		{RefInvalid, "What a block may hold"},
		{TooManyLanes, "Limits"},
	}},
	{"MODEL", "Does what the plan **says** hold together: its names and words, the flow, the links? See [language.md](language.md), [trace.md](trace.md) and [core-model.md](core-model.md).", []struct{ first, name string }{
		{NameUsedTwice, "Names and words"},
		{EdgeAcrossLanes, "Flow and conditions"},
		{RealizesNotAbove, "Links: `realizes` and `guards`"},
		{ForOffPath, "Changes to a domain"},
	}},
	{"DOC", "Is the **document** in order: its frontmatter, parents, versions, proposals and review log? See [documents.md](documents.md).", []struct{ first, name string }{
		{FileUnreadable, "The file and its keys"},
		{ParentNotFound, "Parents"},
		{PlansNotHere, "What is not here, and what is newer"},
		{ProposalOpen, "Proposals"},
		{SecondReviewLog, "The review log"},
	}},
}

// severityTable is the table of severities the generated lists open with.
func severityTable() string {
	return "| Severity | What it means | kalka check exits |\n|---|---|---|\n" +
		"| `blocking` | The file cannot be signed or merged safely: publishing, releasing, transfers, a change of owner and splitting off a seed refuse it. | 1 |\n" +
		"| `error` | The document says something wrong. Publish and Release show it and ask \"anyway?\". | 1 |\n" +
		"| `warning` | Most likely a mistake. Nothing asks. | 2 (1 with `--strict`) |\n" +
		"| `unchecked` | A rule could not run because what it needs is not here; the message says what is missing. | 0 |\n" +
		"| `note` | A fact about the document, not a problem: shown with `--verbose` and in the app. | 0 |\n"
}

// markdown is the rule list for docs/rules.md and the blueprint reference:
// one section per category, one table per topic.
func markdown(heading string, links bool) string {
	var b strings.Builder
	for _, c := range categories {
		q := c.question
		if !links { // the reference is read without the repository
			q = q[:strings.Index(q, "?")+1]
		}
		fmt.Fprintf(&b, "%s %s\n\n%s\n\n", heading, c.id, q)
		next := 0
		for _, r := range All() {
			if !strings.HasPrefix(r.ID, c.id) {
				continue
			}
			if next < len(c.topics) && r.Name == c.topics[next].first {
				if next > 0 {
					b.WriteString("\n")
				}
				fmt.Fprintf(&b, "**%s**\n\n| Rule | Id | Severity | What it means |\n|---|---|---|---|\n", c.topics[next].name)
				next++
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", r.Name, r.ID, r.Severity, strings.ReplaceAll(r.Meaning, "|", `\|`))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// rulesDoc is docs/rules.md, generated from the registry.
func rulesDoc() string {
	return "# kalka rules\n\n" +
		"<!-- Generated from internal/rules; run `go test ./internal/rules -update`. -->\n\n" +
		"Every diagnostic of `kalka check` and of the app is one of these rules (specification 6.17), shown as its name with its id: `unknown-step (MODEL04)`. " +
		"`kalka check --explain` takes either and prints what the rule means, why it exists, and a wrong and a right example. " +
		"How diagnostics, command errors and exit codes fit together is in [errors.md](errors.md).\n\n" +
		"The category says where to look for the fix; the severity says what to do:\n\n" +
		severityTable() + "\n" +
		markdown("##", true)
}

const (
	refStart = "<!-- rules -->\n"
	refEnd   = "<!-- /rules -->\n"
)

// docs/rules.md and the reference's rule list are what the registry
// generates; -update rewrites them.
func TestGeneratedLists(t *testing.T) {
	root := filepath.Join("..", "..")
	doc := filepath.Join(root, "docs", "rules.md")
	ref := filepath.Join(root, "internal", "reference", "BLUEPRINT-REFERENCE.md")
	raw, _ := os.ReadFile(ref)
	s := string(raw)
	i, j := strings.Index(s, refStart), strings.Index(s, refEnd)
	if i < 0 || j < i {
		t.Fatalf("BLUEPRINT-REFERENCE.md has no %q … %q block", strings.TrimSpace(refStart), strings.TrimSpace(refEnd))
	}
	wantRef := s[:i+len(refStart)] + "\n" + markdown("####", false) + s[j:]
	if *update {
		os.WriteFile(doc, []byte(rulesDoc()), 0o644)
		os.WriteFile(ref, []byte(wantRef), 0o644)
		return
	}
	if got, _ := os.ReadFile(doc); string(got) != rulesDoc() {
		t.Error("docs/rules.md is out of date; run go test ./internal/rules -update")
	}
	if s != wantRef {
		t.Error("the rule list in BLUEPRINT-REFERENCE.md is out of date; run go test ./internal/rules -update")
	}
}
