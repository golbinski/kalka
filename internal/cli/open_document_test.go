package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	aDomain = "---\nkalka_kind: domain\nkalka_domain: library.loans\n---\n\n# Loans\n\n```invariants\ninvariant one-reader: A copy is lent to one member at a time\n```\n"
	aPlan   = "---\nkalka_parent: library.loans\n---\n\n# Renew a loan\n\n```goals\ngoal G1: A member keeps a book for longer\n```\n"
)

// tree writes files, by their path, below a new folder.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for rel, text := range files {
		at := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(rel, "/") {
			err = os.MkdirAll(at, 0o700)
		} else {
			err = os.WriteFile(at, []byte(text), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// The folder opened for a document is the first one up that holds what it
// names, and its own when there is none.
func TestFolderAround(t *testing.T) {
	// The folder of blueprints holds the domain, which does not count: the
	// page shows one folder.
	set := tree(t, map[string]string{"cfg/": "", "bp/personal/loans.md": aDomain})
	t.Setenv("KALKA_CONFIG_DIR", filepath.Join(set, "cfg"))
	if code, _, errs := runCLI("setup", "--email", "ida@library.example", "--rendezvous", "peerjs-cloud", "--folder", filepath.Join(set, "bp")); code != 0 {
		t.Fatal(errs)
	}
	many := map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "docs/loans.md": aDomain}
	for i := range 2001 {
		many[fmt.Sprintf("docs/notes/%d.md", i)] = "# A note\n"
	}
	for name, c := range map[string]struct {
		files map[string]string
		want  string
	}{
		"its own is enough":       {map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "docs/plans/loans.md": aDomain, "docs/loans.md": aDomain}, "docs/plans"},
		"it names nothing":        {map[string]string{".git/": "", "docs/plans/renew.md": "# A\n\n```goals\ngoal G1: x\n```\n"}, "docs/plans"},
		"one above":               {map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "docs/domains/loans.md": aDomain}, "docs"},
		"at the root":             {map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "loans.md": aDomain}, "."},
		"nowhere":                 {map[string]string{".git/": "", "docs/plans/renew.md": aPlan}, "docs/plans"},
		"above the repository":    {map[string]string{"docs/.git/": "", "docs/plans/renew.md": aPlan, "loans.md": aDomain}, "docs/plans"},
		"outside a repository":    {map[string]string{"docs/plans/renew.md": aPlan, "docs/loans.md": aDomain}, "docs/plans"},
		"its keys do not parse":   {map[string]string{".git/": "", "docs/plans/renew.md": "---\nkalka_parent: [library.loans\n---\n", "docs/loans.md": aDomain}, "docs/plans"},
		"it is not UTF-8":         {map[string]string{".git/": "", "docs/plans/renew.md": aPlan + "\xff", "docs/loans.md": aDomain}, "docs/plans"},
		"a hidden folder":         {map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "docs/.old/loans.md": aDomain}, "docs/plans"},
		"the limit stops the way": {many, "docs/plans"},
	} {
		root := tree(t, c.files)
		if got := folderAround(filepath.Join(root, "docs", "plans", "renew.md")); got != filepath.Join(root, c.want) {
			t.Errorf("%s: %s, want %s below %s", name, got, c.want, root)
		}
	}
}

// page asks the page that open printed, as a browser does.
func page(t *testing.T, address string) (route string, get func(path string, into any)) {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	r, err := c.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	_, route, _ = strings.Cut(address, "#")
	return route, func(path string, into any) {
		t.Helper()
		r, err := c.Get(address[:strings.Index(address, "/?")] + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(into); err != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("%s: %s %v", path, r.Status, err)
		}
	}
}

// shows is the folder and the document that a page shows, with the rules
// that say that something it names is not here.
func shows(t *testing.T, address string) (dir, rel string, rules []string) {
	t.Helper()
	route, get := page(t, address)
	base := ""
	if rest, ok := strings.CutPrefix(route, "/p/"); ok {
		id, r, _ := strings.Cut(rest, "/")
		base, route = "/p/"+id, "/"+r
	}
	rel, err := url.PathUnescape(strings.TrimPrefix(route, "/doc/"))
	if err != nil || !strings.HasPrefix(route, "/doc/") {
		t.Fatalf("no document in %s", address)
	}
	var st struct{ Project struct{ Dir string } }
	get(base+"/api/status", &st)
	var d struct {
		Rel      string
		Problems []struct{ Rule string }
	}
	get(base+"/api/doc?path="+url.QueryEscape(rel), &d)
	for _, p := range d.Problems {
		if strings.HasSuffix(p.Rule, "-not-here") {
			rules = append(rules, p.Rule)
		}
	}
	return st.Project.Dir, d.Rel, rules
}

// A document opens in a page of its own where kalka does not run.
func TestOpenDocument(t *testing.T) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	design, err := filepath.EvalSymlinks(filepath.Join("..", "..", "design"))
	if err != nil {
		t.Fatal(err)
	}
	if design, err = filepath.Abs(design); err != nil {
		t.Fatal(err)
	}
	const plan = "blueprints/project-folders/one-name.md"
	for _, args := range [][]string{{"open"}, {"view"}, {"open", "--standalone"}} {
		address, said := serves(t, append(args, filepath.Join(design, plan), "--print")...)
		dir, rel, rules := shows(t, address)
		if dir != design || rel != plan || len(rules) > 0 {
			t.Errorf("%v shows %s in %s with %v", args, rel, dir, rules)
		}
		if old := strings.HasPrefix(said, "kalka view is now kalka open\n"); old != (args[0] == "view") {
			t.Errorf("%v said %q", args, said)
		}
	}
	// From another folder, a name with what an address means otherwise, and
	// one that does not parse.
	root := tree(t, map[string]string{"docs/a+b #1 é.md": aPlan, "docs/broken.md": "---\nkalka_parent: [x\n---\n\n# Broken\n", "src/": ""})
	t.Chdir(filepath.Join(root, "src"))
	address, _ := serves(t, "open", filepath.Join("..", "docs", "a+b #1 é.md"), "--print")
	if dir, rel, rules := shows(t, address); dir != filepath.Join(root, "docs") || rel != "a+b #1 é.md" || len(rules) != 1 || rules[0] != "domain-not-here" {
		t.Errorf("shows %s in %s with %v", rel, dir, rules)
	}
	address, _ = serves(t, "open", filepath.Join("..", "docs", "broken.md"), "--print")
	if !strings.HasSuffix(address, "#/doc/broken.md") {
		t.Errorf("the broken one is at %s", address)
	}
}

// With kalka a document of a repository opens as a project folder, and one
// of the folder of blueprints where it belongs, kalka started if need be.
// kalka: kalka.projects#own-place
func TestOpenDocumentInTheApp(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a daemon in a subprocess")
	}
	w := newCLIWorld(t)
	for _, rel := range []string{"personal/renew.md", "lending/renew.md"} {
		at := filepath.Join(w.folder, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(aPlan), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, flag := range []string{"--standalone", "--port=8080"} {
			if code, out, errs := w.kalka("open", at, flag, "--print"); code != exitUsage || out != "" || !strings.HasPrefix(errs, "open: --standalone and --port are for a project folder") {
				t.Errorf("%s %s: %d %q %q", rel, flag, code, out, errs)
			}
		}
	}
	if w.running() {
		t.Fatal("an error started kalka")
	}
	t.Chdir(filepath.Join(w.folder, "lending"))
	for given, want := range map[string]string{
		filepath.Join("..", "personal", "renew.md"): "#/doc/personal%2Frenew.md",
		"renew.md": "#/doc/lending%2Frenew.md",
	} {
		if code, out, errs := w.kalka("open", given, "--print"); code != 0 || !strings.HasSuffix(strings.TrimSpace(out), want) {
			t.Errorf("%s: %d %q %q", given, code, out, errs)
		}
	}
	if !w.running() {
		t.Fatal("kalka was not started")
	}
	root := tree(t, map[string]string{".git/": "", "docs/plans/renew.md": aPlan, "docs/domains/loans.md": aDomain})
	t.Chdir(root)
	for _, cmd := range []string{"open", "view"} {
		code, out, errs := w.kalka(cmd, filepath.Join("docs", "plans", "renew.md"), "--print")
		if code != 0 || !strings.Contains(out, "#/p/") {
			t.Fatalf("%s: %d %q %q", cmd, code, out, errs)
		}
		if dir, rel, rules := shows(t, strings.TrimSpace(out)); dir != filepath.Join(root, "docs") || rel != "plans/renew.md" || len(rules) > 0 {
			t.Errorf("%s shows %s in %s with %v", cmd, rel, dir, rules)
		}
		_, get := page(t, strings.TrimSpace(out))
		var known []struct{ Dir string }
		get("/api/projects", &known)
		if len(known) != 1 || known[0].Dir != filepath.Join(root, "docs") {
			t.Errorf("the switcher has %v", known)
		}
	}
}
