// Package doclinks has a test only: every link between the documents works.
package doclinks

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const root = "../.."

var (
	link    = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	heading = regexp.MustCompile(`^#{1,6} +(.+?) *#*$`)
	fence   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	code    = regexp.MustCompile("`[^`]*`")
	notSlug = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
)

// Every link to a file of the repository leads somewhere, and one to a
// heading names a heading of that file.
func TestLinks(t *testing.T) {
	files := documents(t)
	if !slices.Contains(files, "specification.md") || !slices.Contains(files, "docs/trace.md") {
		t.Fatalf("documents: %v", files)
	}
	n := 0
	for _, f := range files {
		for _, l := range prose(t, f) {
			for _, m := range link.FindAllStringSubmatch(code.ReplaceAllString(l.text, "``"), -1) {
				if problem := follow(f, m[1]); problem != "" {
					t.Errorf("%s:%d: %s", f, l.number, problem)
				}
				n++
			}
		}
	}
	if n < 100 {
		t.Errorf("only %d links read", n)
	}
}

// follow says what is wrong with a link in file, "" when it works or leaves
// the repository.
func follow(file, target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return fmt.Sprintf("%s: %v", target, err)
	}
	if u.Scheme != "" || u.Host != "" {
		return ""
	}
	to := file
	if u.Path != "" {
		to = filepath.ToSlash(filepath.Join(filepath.Dir(file), filepath.FromSlash(u.Path)))
	}
	if _, err := os.Stat(filepath.Join(root, to)); err != nil {
		return fmt.Sprintf("%s: there is no %s", target, to)
	}
	if u.Fragment == "" || filepath.Ext(to) != ".md" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(root, to))
	if err != nil {
		return err.Error()
	}
	if !slices.Contains(anchors(string(raw)), u.Fragment) {
		return fmt.Sprintf("%s: %s has no heading #%s", target, to, u.Fragment)
	}
	return ""
}

func TestAnchors(t *testing.T) {
	got := anchors("# The `kalka_` keys\n\n```\n# no\n```\n\n## 9. Knowledge paths\n## Two: *a* & [b](c.md)\n## Two: a & b\n")
	want := []string{"the-kalka_-keys", "9-knowledge-paths", "two-a--b", "two-a--b-1"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	for target, want := range map[string]string{
		"docs/trace.md":                       "",
		"docs/no.md":                          "there is no docs/no.md",
		"docs/language.md#9-knowledge-paths":  "",
		"docs/language.md#9-knowledge-path":   "has no heading",
		"https://example.org/no.md#no":        "",
		"#no-such-heading-in-the-readme-file": "has no heading",
	} {
		if got := follow("README.md", target); (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
	}
}

// anchors are the names GitHub gives the headings.
func anchors(text string) []string {
	var out []string
	seen := map[string]int{}
	for _, l := range outside(text) {
		m := heading.FindStringSubmatch(l.text)
		if m == nil {
			continue
		}
		s := regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(m[1], "$1")
		s = strings.ReplaceAll(notSlug.ReplaceAllString(strings.ToLower(s), ""), " ", "-")
		n := seen[s]
		seen[s]++
		if n > 0 {
			s = fmt.Sprintf("%s-%d", s, n)
		}
		out = append(out, s)
	}
	return out
}

type line struct {
	number int
	text   string
}

// outside are the lines outside code blocks.
func outside(text string) []line {
	var out []line
	in := ""
	for i, l := range strings.Split(text, "\n") {
		l = strings.TrimSuffix(l, "\r")
		m := fence.FindStringSubmatch(l)
		switch {
		case in == "" && m != nil:
			in = m[1]
		case in == "":
			out = append(out, line{i + 1, l})
		case m != nil && strings.HasPrefix(m[1], in) && strings.Trim(strings.TrimSpace(l), in[:1]) == "":
			in = ""
		}
	}
	return out
}

func prose(t *testing.T, file string) []line {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		t.Fatal(err)
	}
	return outside(string(raw))
}

// documents are the Markdown files of the repository, by their paths.
func documents(t *testing.T) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path == filepath.Join(root, "site", "src", "content") {
			return filepath.SkipDir // written by tools/site, which follows its links
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "testdata", "dist", "build"}, d.Name())) {
			return filepath.SkipDir
		}
		if filepath.Ext(path) == ".md" {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
