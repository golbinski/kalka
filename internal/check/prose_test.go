package check_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

// The context ends with the prose of the domains (spec 6.18): tables, lists
// and code as written, no typed block, and the root that two paths share
// once. testdata/prose holds the documents and what kalka context prints.
//
// kalka: kalka.language#prose-is-not-cut, kalka.language#same-answer
func TestContextProse(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "prose")
	want, err := os.ReadFile(filepath.Join(dir, "leave-with-a-neighbour.context"))
	if err != nil {
		t.Fatal(err)
	}
	c := contextIn(t, dir, "leave-with-a-neighbour.md", false)
	if got := c.Markdown(); got != string(want) {
		t.Errorf("got\n%s", got)
	}
	// A domain gets the prose of those above it, not its own.
	c = contextIn(t, dir, "parcels.delivery-domain.md", false)
	if len(c.Prose) != 1 || c.Prose[0].Name != "parcels" {
		t.Errorf("a domain as the focus: %+v", c.Prose)
	}
}

// proseFolder writes documents by name: a domain is called <name>-domain.md.
func proseFolder(t *testing.T, docs map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range docs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.ReplaceAll(text, "~~~", "```")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func domainText(name, parent, body string) string {
	if parent != "" {
		parent = "kalka_parent: " + parent + "\n"
	}
	return fmt.Sprintf("---\nkalka_kind: domain\nkalka_domain: %s\n%s---\n# The %s\n\n%s\n", name, parent, name, body)
}

func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }

// printed lists the domains whose prose is there, and with its words in
// brackets each that is only named.
func printed(c check.AgentContext) string {
	var out []string
	for _, p := range c.Prose {
		if p.Text != "" {
			out = append(out, p.Name)
		} else {
			out = append(out, fmt.Sprintf("(%s %d %s)", p.Name, p.Words, strings.Join(p.Headings, "+")))
		}
	}
	return strings.Join(out, " ")
}

// kalka: kalka.language#prose-is-not-cut, kalka.language#not-read-is-said
func TestContextProseLimit(t *testing.T) {
	plan := func(parent string) string { return "---\nkalka_parent: " + parent + "\n---\n# Plan\n\nText.\n" }
	dir := proseFolder(t, map[string]string{
		"a-domain.md":     domainText("a", "", "## Loans\n\n"+words(2000)+"\n\n## Fees\n\n"+words(10)),
		"a.b-domain.md":   domainText("a.b", "a", words(1500)),
		"a.b.c-domain.md": domainText("a.b.c", "a.b", words(900)),
		"a.d-domain.md":   domainText("a.d", "a", "## All\n\n"+words(4500)),
		"a.e-domain.md":   domainText("a.e", "a", "~~~glossary\nterm x: y\n~~~"),
		"deep.md":         plan("a.b.c"),
		"two.md":          plan("[a.d, a.b.c]"),
		"bare.md":         plan("a.e"),
		"none.md":         "---\nkalka_kind: blueprint\n---\n# Plan\n",
		"gone.md":         plan("[a.b, z]"),
	})
	for _, x := range []struct {
		file, prose string
		gaps        []string
	}{
		// The root does not fit any more; the named ones come first.
		{"deep.md", "a.b.c a.b (a 2012 Loans+Fees)", []string{"- Prose of 2 domains at the end, 2,400 words; not printed: a (2,012 words).\n"}},
		// A named one too large by itself does not stop the next one, and the
		// root stands after all that are below it.
		{"two.md", "(a.d 4501 All) a.b.c a.b (a 2012 Loans+Fees)", []string{"not printed: a.d (4,501 words), a (2,012 words).\n"}},
		{"bare.md", "a", []string{"- Prose of 1 domain at the end, 2,012 words.\n"}},
		{"none.md", "", nil},
		{"gone.md", "a.b a", []string{"- Not here: domain version z.\n", "- Prose of 2 domains at the end, 3,512 words.\n"}},
	} {
		c := contextIn(t, dir, x.file, false)
		md := c.Markdown()
		if got := printed(c); got != x.prose {
			t.Errorf("%s: %s, want %s", x.file, got, x.prose)
		}
		for _, g := range x.gaps {
			if !strings.Contains(md, g) {
				t.Errorf("%s lacks %q:\n%.1500s", x.file, g, md)
			}
		}
		if x.prose == "" && strings.Contains(md, "Prose of") {
			t.Errorf("%s:\n%s", x.file, md)
		}
	}
	md := contextIn(t, dir, "two.md", false).Markdown()
	if !strings.Contains(md, "### a.d: The a.d\n\nNot printed, 4,501 words: All. Read it with `kalka context two.md --prose a.d`.\n\n### a.b.c: The a.b.c\n\nword") {
		t.Errorf("a domain that is not printed:\n%.1200s", md)
	}
	// In full there is no limit.
	if got := printed(contextIn(t, dir, "two.md", true)); got != "a.d a.b.c a.b a" {
		t.Errorf("full: %s", got)
	}
	// --prose prints one, whatever its size.
	f := docfolder.New(dir)
	o := check.Options{Domains: f.Tree(), Docs: f}
	d := parseFile(t, filepath.Join(dir, "two.md"))
	if p, err := check.ProseContext(d, o, "a.d"); err != nil || p.Words != 4501 || !strings.HasPrefix(check.ProseMarkdown(p), "# Prose of a.d: The a.d\n\nIt explains, with tables and examples. Where it does not fit an invariant, the invariant counts.\n\n## All\n\nword word") {
		t.Errorf("--prose a.d: %v %.200s", err, check.ProseMarkdown(p))
	}
	if _, err := check.ProseContext(d, o, "a.e"); err == nil || !strings.Contains(err.Error(), "the domains there are a.d, a.b.c, a.b, a") {
		t.Errorf("--prose of a domain that is not on the paths: %v", err)
	}
	if p, err := check.ProseContext(parseFile(t, filepath.Join(dir, "bare.md")), o, "a.e"); err != nil || !strings.Contains(check.ProseMarkdown(p), "It has none") {
		t.Errorf("--prose of a domain without: %v", err)
	}
	// Domains that say nothing outside their blocks change one line.
	dir = proseFolder(t, map[string]string{"a-domain.md": domainText("a", "", "~~~invariants\ninvariant L1: One loan\n~~~"), "p.md": plan("a")})
	if md := contextIn(t, dir, "p.md", false).Markdown(); !strings.Contains(md, "- Prose of the domains: they have none.\n") || strings.Contains(md, "## Prose") {
		t.Errorf("no prose:\n%s", md)
	}
}

// The prose is that of the version the plan rests on, and the newer one
// where two paths hold two; the plan above is named, and its prose is not
// given.
func TestContextProseVersions(t *testing.T) {
	const id = "8d1c0f2a-4b7e-4c39-9a51-000000000001"
	domain := func(name string, v int, parent, body string) string {
		return strings.Replace(domainText(name, parent, body), "---\n# ", fmt.Sprintf("kalka_team: post\nkalka_version: %d\n---\n# ", v), 1)
	}
	dir := proseFolder(t, map[string]string{
		"parcels-domain@v1.md": domain("parcels", 1, "", "The old text, about a depot.\n\n~~~glossary\nterm depot: Where parcels wait\nterm scale: What weighs\n~~~"),
		"parcels-domain@v2.md": domain("parcels", 2, "", "The new text, about a scale.\n\n~~~glossary\nterm depot: Where parcels wait\nterm scale: What weighs\n~~~"),
		"parcels.x-domain.md":  domain("parcels.x", 1, "post/parcels@v2", "X."),
		"old.md":               "---\nkalka_parent: post/parcels@v1\n---\n# Old\n",
		"both.md":              "---\nkalka_parent: [post/parcels@v1, post/parcels.x@v1]\n---\n# Both\n",
		"epic.md":              "---\nkalka_id: " + id + "\nkalka_parent: post/parcels@v1\n---\n# The epic\n\nIt says more here.\n",
		"story.md":             "---\nkalka_parent: " + id + "\n---\n# Story\n",
	})
	old := contextIn(t, dir, "old.md", false)
	if len(old.Prose) != 1 || old.Prose[0].Version != 1 || old.Prose[0].Text != "The old text, about a depot." {
		t.Errorf("a pinned version: %+v", old.Prose)
	}
	// A term that only the prose uses is defined.
	if got := termRefs(old); len(got) != 1 || got[0] != "parcels#depot" {
		t.Errorf("terms of the prose: %v", got)
	}
	both := contextIn(t, dir, "both.md", false)
	if got := printed(both); got != "parcels parcels.x" || both.Prose[0].Version != 2 {
		t.Errorf("two versions: %s %+v", got, both.Prose)
	}
	md := contextIn(t, dir, "story.md", false).Markdown()
	if !strings.Contains(md, "- The parent plan's own prose is not here: \"The epic\", ") || !strings.Contains(md, "epic.md, 4 words.\n") || strings.Contains(md, "It says more here") || !strings.Contains(md, "The old text") {
		t.Errorf("below a plan:\n%s", md)
	}
}

// In the sample each plan gets the prose of its domains, and no typed block.
func TestContextProseOfTheSample(t *testing.T) {
	dir := filepath.Join(samplesDir, "seastar")
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	for _, f := range files {
		d := parseFile(t, f)
		if d.IsDomain() || d.PlanParent() == "" && len(d.DomainRefsNamed()) == 0 {
			continue
		}
		c := contextIn(t, dir, filepath.Base(f), false)
		_, text, ok := strings.Cut(c.Markdown(), "\n## Prose of the domains\n")
		if !ok || strings.Contains(text, "```invariants") || strings.Contains(text, "```glossary") {
			t.Errorf("%s:\n%s", filepath.Base(f), text)
		}
		for _, p := range c.Prose {
			if p.Text == "" || strings.Count(text, "\n### "+p.Name+": ") != 1 {
				t.Errorf("%s: the prose of %s", filepath.Base(f), p.Name)
			}
		}
	}
}
