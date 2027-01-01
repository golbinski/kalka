package check_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func others(c interface{ Markdown() string }) string {
	_, s, ok := strings.Cut(c.Markdown(), "- Other domains here")
	if !ok {
		return ""
	}
	s, _, _ = strings.Cut(s, "\n\n")
	return "- Other domains here" + s
}

// A plan is told which domains there are that it does not name, and where it
// would name one (spec 6.18).
//
// kalka: kalka.language#other-domains-are-named
func TestContextOtherDomains(t *testing.T) {
	const id = "8d1c0f2a-4b7e-4c39-9a51-000000000001"
	dir := proseFolder(t, map[string]string{
		"lib-domain.md":      domainText("lib", "", "x"),
		"lib.a-domain.md":    domainText("lib.a", "lib", "x"),
		"lib.b-domain.md":    domainText("lib.b", "lib", "x"),
		"lib.b.c-domain.md":  domainText("lib.b.c", "lib.b", "x"),
		"desk-domain.md":     domainText("desk", "", "x"),
		"library-domain.md":  domainText("library", "", "x"),
		"old-domain.md":      strings.Replace(domainText("old", "", "x"), "---\n#", "kalka_archived: 2026-01-01T00:00:00Z\n---\n#", 1),
		"draft-domain.md":    strings.Replace(domainText("draft", "", "x"), "---\n#", "kalka_team: post\n---\n#", 1),
		"released-domain.md": strings.Replace(domainText("parcels", "", "x"), "---\n#", "kalka_team: post\nkalka_version: 1\n---\n#", 1),
		"plan.md":            "---\nkalka_parent: lib.a\n---\n# Plan\n",
		"bare.md":            "---\nkalka_kind: blueprint\n---\n# Bare\n",
		"epic.md":            "---\nkalka_id: " + id + "\nkalka_parent: [lib.b.c, lib.a, desk, library, post/parcels@v1]\n---\n# The epic\n",
		"story.md":           "---\nkalka_parent: " + id + "\n---\n# Story\n",
		"orphan.md":          "---\nkalka_parent: 8d1c0f2a-4b7e-4c39-9a51-000000000009\n---\n# Orphan\n",
	})
	const head = "- Other domains here, which this plan does not name; nothing of them is listed below:\n"
	const tail = "  Name one in kalka_parent if the plan could break its rules. `kalka invariants <file>` lists them."
	const all = "  - desk: The desk\n  - lib: The lib\n  - lib.a: The lib.a\n  - lib.b: The lib.b\n  - lib.b.c: The lib.b.c\n  - library: The library\n  - post/parcels: The parcels\n"
	for file, want := range map[string]string{
		// Those of the same tree first: library is another one.
		"plan.md":         head + "  - lib.b: The lib.b\n  - lib.b.c: The lib.b.c\n  - desk: The desk\n  - library: The library\n  - post/parcels: The parcels\n" + tail,
		"bare.md":         head + all + tail,
		"epic.md":         "",
		"story.md":        "",
		"orphan.md":       "",
		"lib.a-domain.md": "",
	} {
		if got := others(contextIn(t, dir, file, false)); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", file, got, want)
		}
	}
	// Below a plan, that plan names the domains.
	for i := range 22 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("z%d-domain.md", i)), []byte(domainText(fmt.Sprintf("z%02d", i), "", "x")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := others(contextIn(t, dir, "story.md", false))
	if strings.Count(got, "\n  - z") != 20 || !strings.Contains(got, "\n  - and 2 more\n  The domains are named in the plan above, \"The epic\": name one there if this plan could break its rules.") {
		t.Errorf("below a plan:\n%s", got)
	}
	if c := contextIn(t, dir, "story.md", false); len(c.OtherDomains) != 22 {
		t.Errorf("as JSON: %d", len(c.OtherDomains))
	}
}

// The case that the list is for: a plan of the sample that forgets a domain
// hears of it, and the list stays short.
func TestContextOtherDomainsOfTheSample(t *testing.T) {
	src := filepath.Join(samplesDir, "seastar")
	files, _ := filepath.Glob(filepath.Join(src, "*.md"))
	docs := map[string]string{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		docs[filepath.Base(f)] = string(raw)
	}
	for name := range docs {
		if got := others(contextIn(t, src, name, false)); len(strings.Fields(got)) > 100 {
			t.Errorf("%s has %d words", name, len(strings.Fields(got)))
		}
	}
	const plan, parents = "move-a-connection.md", "kalka_parent: [seastar.net.rpc, seastar.shards]"
	if !strings.Contains(docs[plan], parents) {
		t.Fatal("the sample changed")
	}
	docs[plan] = strings.Replace(docs[plan], parents, "kalka_parent: seastar.net.rpc", 1)
	if got := others(contextIn(t, proseFolder(t, docs), plan, false)); !strings.Contains(got, "\n  - seastar.shards: Shards and messages\n") {
		t.Errorf("without seastar.shards:\n%s", got)
	}
}
