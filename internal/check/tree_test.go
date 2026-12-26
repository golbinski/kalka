package check_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

// node writes a domain node of the team lending: its name, its parent pin
// ("" for the root), its version and its typed blocks.
func node(t *testing.T, dir, file, name, parent string, v int, body string) {
	t.Helper()
	fm := "---\nkalka_kind: domain\nkalka_domain: " + name + "\nkalka_team: lending\n"
	if parent != "" {
		fm += "kalka_parent: " + parent + "\n"
	}
	fm += "kalka_version: " + string(rune('0'+v)) + "\n---\n# " + name + "\n\n"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(fm+body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gloss(body string) string { return "```glossary\n" + body + "```\n\n" }
func invs(body string) string  { return "```invariants\n" + body + "```\n\n" }

const libraryRoot = "term member: A person registered with the library\n  alias patron\nterm loan: One copy lent to one member\n  form loans\nterm copy: One physical item of a title\n  form copies\n"

// library is a domain tree: library@v1 and v2, reservations on v2, fines
// on v1, and the given extra nodes.
func library(t *testing.T, extra func(dir string)) *docfolder.Folder {
	dir := t.TempDir()
	libDir[t.Name()] = dir
	node(t, dir, "lending-library-domain@v1.md", "library", "", 1, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\n"))
	node(t, dir, "lending-library-domain@v2.md", "library", "", 2, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\n"))
	node(t, dir, "lending-library-domain.md", "library", "", 2, gloss(libraryRoot)+invs("invariant L1: A member has at most ten loans\n"))
	node(t, dir, "lending-library.reservations-domain.md", "library.reservations", "lending/library@v2", 1,
		gloss("term hold: A copy kept at the desk for the member first in the queue\nterm queue: The reservations of one title, in order\n  see member\n")+
			invs("invariant R1: A hold waits seven days\ninvariant R2: A loan of a copy whose title has a queue cannot be renewed\n"))
	node(t, dir, "lending-library.fines-domain.md", "library.fines", "lending/library@v1", 1,
		gloss("term hold: A block on a member's card until a fine is paid\n"))
	if extra != nil {
		extra(dir)
	}
	return docfolder.New(dir)
}

func checkNode(t *testing.T, f *docfolder.Folder, file, parts string) (string, check.Result) {
	t.Helper()
	d := byPath(t, file)
	r := check.Document(d, check.Options{Domains: f.Tree(), Docs: f})
	return ruleList(r.Problems, parts), r
}

// libDir is the folder library last wrote, by test.
var libDir = map[string]string{}

// byPath parses a file of the folder library last wrote.
func byPath(t *testing.T, file string) *bp.Document {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(libDir[t.Name()], file))
	if err != nil {
		t.Fatal(err)
	}
	d, err := bp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// A subdomain inherits its ancestors' terms and invariants, and its own
// rules run against them (spec 6.12).
func TestDomainTree(t *testing.T) {
	f := library(t, nil)
	got, r := checkNode(t, f, "lending-library.reservations-domain.md", "domain glossary reference")
	if got != "" {
		t.Errorf("reservations: %q", got)
	}
	// The glossary is the whole path: root terms first, then the node's.
	var names []string
	for _, x := range r.Glossary.Terms {
		names = append(names, x.Domain+"#"+x.Term)
	}
	if strings.Join(names, " ") != "library#member library#loan library#copy library.reservations#hold library.reservations#queue" {
		t.Errorf("terms %v", names)
	}
	// R2 mentions the inherited loan: shown on the term.
	for _, x := range r.Glossary.Terms {
		if x.Term == "loan" && !slices.ContainsFunc(x.Rules, func(r bp.TermRule) bool { return r.Ref == "R2" }) {
			t.Errorf("loan rules %+v", x.Rules)
		}
	}
	// fines pins library@v1 while v2 is out: parent newer, information.
	if got, _ := checkNode(t, f, "lending-library.fines-domain.md", "domain"); got != "parent-domain-newer" {
		t.Errorf("fines: %q", got)
	}
}

func TestDomainTreeRules(t *testing.T) {
	for _, c := range []struct {
		name, file, dom, parent, body, want string
	}{
		{"redefines an inherited term", "a.md", "library.desk", "lending/library@v2", gloss("term loan: Something else\n"), "term-redefined"},
		{"repeats an inherited term", "a.md", "library.desk", "lending/library@v2", gloss("term loan: One copy lent to one member\n"), "term-repeated"},
		{"repeats one and adds an alias", "a.md", "library.desk", "lending/library@v2", gloss("term loan: One copy lent to one member\n  alias lending\n"), "term-redefined"},
		{"an inherited alias as a term", "a.md", "library.desk", "lending/library@v2", gloss("term patron: A sponsor\n"), "term-redefined"},
		{"an invariant on inherited terms", "a.md", "library.desk", "lending/library@v2", invs("invariant K1: A loan lasts at most three weeks\n"), ""},
		{"see an inherited term", "a.md", "library.desk", "lending/library@v2", gloss("term desk: Where a member is served\n  see member\n"), ""},
		{"see nothing", "a.md", "library.desk", "lending/library@v2", gloss("term desk: Where a member is served\n  see fine\n"), "unknown-term"},
		{"not under its parent", "a.md", "desk", "lending/library@v2", gloss("term desk: x\n"), "subdomain-name-mismatch"},
		{"parent version not here", "a.md", "library.desk", "lending/library@v7", gloss("term desk: x\n"), "domain-not-here"},
		{"same as a sibling", "a.md", "library.desk", "lending/library@v2", gloss("term queue: The reservations of one title, in order\n"), "term-shared-by-siblings"},
	} {
		f := library(t, func(dir string) { node(t, dir, c.file, c.dom, c.parent, 1, c.body) })
		if got, _ := checkNode(t, f, c.file, "domain glossary"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// A cycle of pins.
	f := library(t, func(dir string) {
		node(t, dir, "x.md", "library.x", "lending/library.x.y@v1", 1, "")
		node(t, dir, "y.md", "library.x.y", "lending/library.x@v1", 1, "")
	})
	if got, _ := checkNode(t, f, "x.md", "domain"); !strings.Contains(got, "parent-cycle") {
		t.Errorf("cycle: %q", got)
	}
}

func blueprintIn(t *testing.T, fm, body string) *bp.Document {
	t.Helper()
	d, err := bp.Parse([]byte("---\n" + fm + "\n---\n# Plan\n\n" + body))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// A plan on a subdomain is linked against the whole path; on two
// branches, a word they define differently is written qualified.
func TestPlanOnTheTree(t *testing.T) {
	f := library(t, nil)
	o := check.Options{Domains: f.Tree(), Docs: f}
	d := blueprintIn(t, "kalka_parent: lending/library.reservations@v1", "A patron's hold.\n\n")
	if got := ruleList(check.Document(d, o).Problems, "glossary invariant domain reference"); got != "alias-used" {
		t.Errorf("one branch: %q", got)
	}
	// An invariant of a domain off the path.
	d = blueprintIn(t, "kalka_parent: lending/library.reservations@v1", "```trace\nlane business\nstep B1: x\n  guards library.fines#F1\nlane code\nstep C1: y\n  realizes B1\n  ref gh:a.go\n```\n")
	if got := ruleList(check.Document(d, o).Problems, "invariant"); got != "unknown-invariant" {
		t.Errorf("off the path: %q", got)
	}
	// Two branches: hold means two things; library pinned at two versions.
	two := "kalka_parent: [lending/library.reservations@v1, lending/library.fines@v1]"
	d = blueprintIn(t, two, "A hold, a library.fines#hold and a member.\n")
	r := check.Document(d, o)
	if got := ruleList(r.Problems, "domain"); got != "ancestor-versions-differ word-ambiguous" {
		t.Errorf("two branches: %q", got)
	}
	for _, p := range r.Problems {
		if p.Rule == "word-ambiguous" && !strings.Contains(p.Message, "library.fines#hold or library.reservations#hold") {
			t.Errorf("word-ambiguous: %s", p.Message)
		}
	}
}

// A for naming a new child of a path node founds it; one naming a child
// that exists off the path is for-off-path, not a second founding (language 7.3).
func TestForOffThePath(t *testing.T) {
	f := library(t, nil)
	o := check.Options{Domains: f.Tree(), Docs: f}
	d := blueprintIn(t, "kalka_parent: lending/library.reservations@v1", "```invariants\nfor library.renewals\n\ninvariant N1: A loan is renewed online\n```\n")
	if got := ruleList(check.Document(d, o).Problems, "for"); got != "for-item-effect" {
		t.Errorf("a new child: %q", got)
	}
	d = blueprintIn(t, "kalka_parent: lending/library.reservations@v1", "```glossary\nfor library.fines\n\nterm fine: Money owed for a late return\n```\n")
	r := check.Document(d, o)
	if got := ruleList(r.Problems, "for"); got != "for-off-path" || !strings.Contains(fmt.Sprint(r.Problems), "exists (v1)") {
		t.Errorf("an existing node off the path: %q %v", got, r.Problems)
	}
}

// domain-newer is information only when a newer version changes what the plan
// uses (spec 6.12).
//
// kalka: kalka.documents#pinned-reads
func TestNewerVersionTouched(t *testing.T) {
	dir := t.TempDir()
	base := gloss("term loan: One copy lent\nterm fine: Money owed\n") + invs("invariant I1: A loan lasts three weeks\n")
	node(t, dir, "lending-loans-domain@v1.md", "loans", "", 1, base)
	node(t, dir, "lending-loans-domain.md", "loans", "", 2, strings.Replace(base, "Money owed", "A charge for a late return", 1))
	f := docfolder.New(dir)
	o := check.Options{Domains: f.Tree(), Docs: f}
	for _, c := range []struct{ body, want string }{
		{"A loan ends.\n", ""},
		{"A fine is charged.\n", "domain-newer"},
	} {
		d := blueprintIn(t, "kalka_parent: lending/loans@v1", c.body)
		r := check.Document(d, o)
		if got := ruleList(r.Problems, "reference"); got != c.want {
			t.Errorf("%q: %q, want %q", c.body, got, c.want)
		}
		// The words are those of the pinned version either way.
		for _, x := range r.Glossary.Terms {
			if x.Term == "fine" && x.Definition != "Money owed" {
				t.Errorf("fine is read as %q", x.Definition)
			}
		}
		if len(r.Glossary.Terms) != 2 {
			t.Errorf("terms %+v", r.Glossary.Terms)
		}
	}
}

// A domain document points at no code (ref-in-domain).
func TestDomainCodeRefs(t *testing.T) {
	d, _ := bp.Parse([]byte("---\nkalka_kind: domain\nkalka_domain: loans\n---\n# Loans\n\n## Flow\n\n```trace\nlane business\nstep B1: A member returns a copy\n  ref gh:src/loans.py\n```\n"))
	if got := ruleList(check.Document(d, check.Options{}).Problems, "domain"); got != "ref-in-domain" {
		t.Errorf("domain ref: %q", got)
	}
}

// A subdomain writes in its parent's words: its text is linked against
// its whole path, aliases and all.
func TestDomainLinksItsPath(t *testing.T) {
	f := lendingFolder(t)
	d, _ := bp.Parse([]byte("---\nkalka_kind: domain\nkalka_domain: loans.renewals\nkalka_team: lending\nkalka_parent: lending/loans@v2\nkalka_version: 1\n---\n# Renewals\n\nA member renews a borrowing.\n\n```glossary\nterm renewal: Another period\n```\n"))
	r := check.Document(d, check.Options{Domains: f})
	if got := ruleList(r.Problems, "glossary"); got != "alias-used" {
		t.Errorf("rules %q", got)
	}
	if g := r.Glossary; g.State != check.GlossaryHeld || len(g.Terms) != 3 {
		t.Errorf("glossary %+v", g)
	}
}
