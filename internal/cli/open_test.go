package cli

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/github"
)

// kalka open with an address reads the folder from GitHub, says what it
// serves and at which commit, and serves it as any project folder.
func TestOpenAddress(t *testing.T) {
	const commit = "17a843618cce9d6d6e741f6d093c511b10a90641"
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case p == "/repos/org/svc/commits/main":
			fmt.Fprint(w, commit)
		case p == "/repos/org/svc/git/trees/"+commit+":docs/plans":
			fmt.Fprint(w, `{"tree":[{"path":"hold.md","mode":"100644","type":"blob","size":60},{"path":"big.md","mode":"100644","type":"blob","size":9000000}]}`)
		case p == "/repos/org/svc/git/trees/"+commit+":notes":
			fmt.Fprint(w, `{"tree":[{"path":"README.md","mode":"100644","type":"blob","size":9}]}`)
		case p == "/org/svc/"+commit+"/docs/plans/hold.md":
			fmt.Fprint(w, "# Hold a book\n\n```goals\ngoal G1: A book is held\n```\n")
		case p == "/org/svc/"+commit+"/notes/README.md":
			fmt.Fprint(w, "# Notes\n")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer hub.Close()
	old := viewer
	defer func() { viewer = old }()
	viewer = func() (github.Client, bool) {
		return github.Visitor{Fetch: github.HTTP, APIBase: hub.URL, RawBase: hub.URL}, false
	}

	for address, want := range map[string]string{
		"https://github.com/org/none":                           "open: org/none does not exist, or it is private: to read a private repository, sign in with gh auth login",
		"https://github.com/org/svc/tree/main/notes":            "open: there are no plans of kalka in org/svc, notes at 17a8436",
		"https://github.com/org/svc/tree/main/nope":             "open: nope in org/svc does not exist",
		"https://github.com/org/svc/issues/4":                   "open: ",
		github.Site + "github/?repo=org/svc&path=nope&ref=main": "open: nope in org/svc does not exist",
		github.Site + "view/?repo=org/svc&path=../etc":          "open: \"../etc\" is not a path in a repository",
		github.Site + "github/":                                 "open: the link names no repository",
	} {
		var out, errs bytes.Buffer
		if code := cmdOpen([]string{address, "--print"}, &out, &errs); code != exitProblems || !strings.HasPrefix(errs.String(), want) || out.Len() > 0 {
			t.Errorf("%s: %d %q %q", address, code, out.String(), errs.String())
		}
	}

	// A link to the page opens at the same place, whatever file it names.
	for link, want := range map[string]string{
		"github/?repo=org/svc&path=docs/plans&ref=main#/trace/hold.md/1?node=C5": "#/trace/hold.md/1?node=C5",
		"view/?repo=org/svc&path=docs/plans/hold.md&ref=main#/graph/a%20b.md":    "#/graph/a%20b.md",
		"view/?repo=org/svc&path=docs/plans/hold.md&ref=main":                    "#/doc/hold.md",
		"github/?repo=org/svc&path=docs/plans&ref=main":                          "",
	} {
		at, hash, ok, err := github.ParsePage(github.Site + link)
		if !ok || err != nil {
			t.Fatal(link, err)
		}
		ctx, stop := context.WithCancel(context.Background())
		r, w := io.Pipe()
		done := make(chan int, 1)
		go func() { done <- serveAddress(ctx, at, hash, t.TempDir(), 0, true, w, io.Discard) }()
		page, err := bufio.NewReader(r).ReadString('\n')
		_, token, _ := strings.Cut(strings.TrimSpace(page), "?token=")
		if _, got, _ := strings.Cut(token, "#"); err != nil || strings.TrimPrefix(want, "#") != got {
			t.Errorf("%s opens %q: %v", link, page, err)
		}
		stop()
		<-done
	}

	ctx, stop := context.WithCancel(context.Background())
	outR, outW := io.Pipe()
	var errs bytes.Buffer
	done := make(chan int, 1)
	go func() {
		at, _ := github.ParseURL("https://github.com/org/svc/blob/main/docs/plans/hold.md")
		done <- serveAddress(ctx, at, "", t.TempDir(), 0, true, outW, &errs)
	}()
	page, err := bufio.NewReader(outR).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	page = strings.TrimSpace(page)
	if !strings.HasSuffix(page, "#/doc/hold.md") {
		t.Errorf("the page is %s", page)
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	if r, err := c.Get(page); err != nil {
		t.Fatal(err)
	} else {
		r.Body.Close()
	}
	r, err := c.Get(page[:strings.Index(page, "/?")] + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()
	for _, want := range []string{`"repo":"org/svc"`, `"path":"docs/plans"`, `"commit":"` + commit + `"`, `"name":"plans"`, `"left":["big.md: `} {
		if !strings.Contains(string(body), want) {
			t.Errorf("no %s in %s", want, body)
		}
	}
	stop()
	if code := <-done; code != exitOK {
		t.Errorf("ended with %d", code)
	}
	said := errs.String()
	if !strings.Contains(said, "kalka: serving org/svc, docs/plans at 17a8436; stop with Ctrl-C\n") || !strings.Contains(said, "left out big.md") {
		t.Errorf("said %q", said)
	}
}

// What kalka cannot show is an error that names it, and nothing starts.
func TestOpenNothing(t *testing.T) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	t.Setenv(NoStartEnv, "1")
	t.Chdir(t.TempDir())
	for file, why := range map[string]string{
		"README.md":     "is not a document of kalka: it has no kalka_ key and no typed block",
		"main.go":       "is not a Markdown file",
		"plan":          "is not a Markdown file",
		"plan.markdown": "is not read by kalka: the name of a document ends in .md",
		".plan.md":      "is hidden: kalka leaves out names that begin with a dot",
	} {
		if err := os.WriteFile(file, []byte("# A plan\n\n```sh\nkalka open\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := runCLI("open", file); code != exitProblems || out != "" || errs != "open: "+file+" "+why+"\n" {
			t.Errorf("%s: %d %q %q", file, code, out, errs)
		}
	}
	for _, given := range []string{"docs/plnas", "docs/plnas.md", "https://gitlab.com/a/b", "kalka://join/abc", "abcd"} {
		want := "open: " + given + " is not a folder, a document, an address on GitHub or an invitation\n"
		if code, out, errs := runCLI("open", given); code != exitProblems || out != "" || errs != want {
			t.Errorf("%s: %d %q %q", given, code, out, errs)
		}
	}
	token := testInvite().Token()
	for _, args := range [][]string{{"--port", "8080"}, {"--standalone"}, {token, "--standalone"}} {
		if code, out, errs := runCLI(append([]string{"open"}, args...)...); code != exitUsage || out != "" || errs != "open: --standalone and --port are for a project folder, a document in one or an address on GitHub\n" {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	// A folder of that name goes first.
	for _, dir := range []string{"github.com/org/svc", "abcd"} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if _, said := serves(t, "open", dir, "--print"); !strings.HasPrefix(said, "kalka: serving ") {
			t.Errorf("the folder %s: %q", dir, said)
		}
	}
}

// serves runs kalka until it printed the address of a page it serves, and
// gives that and the first line it said.
func serves(t *testing.T, args ...string) (page, said string) {
	t.Helper()
	cmd := kalkaCmd(args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	errs, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	said, _ = bufio.NewReader(errs).ReadString('\n')
	page, err = bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("%v: %v, it said %s", args, err, said)
	}
	return strings.TrimSpace(page), said
}

// A folder needs no setup, and the old spelling does what it did.
func TestOpenFolder(t *testing.T) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("plan.md", []byte("# A plan\n\n```goals\ngoal G1: It works\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		said string
	}{
		{[]string{"open", "."}, "kalka: serving "},
		{[]string{"open", dir}, "kalka: serving "},
		{[]string{"view"}, "kalka view is now kalka open .\n"},
		{[]string{"view", "--port", "0"}, "kalka view is now kalka open .\n"},
		{[]string{"view", "."}, "kalka view is now kalka open\n"},
	} {
		page, said := serves(t, append(c.args, "--print")...)
		r, err := http.Get(page)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusOK || !strings.HasPrefix(said, c.said) || strings.Contains(said, "read only") {
			t.Errorf("%v: %s, said %q", c.args, r.Status, said)
		}
	}
}

// With kalka running a folder opens in the app, and alone when asked.
func TestOpenFolderInTheApp(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a daemon in a subprocess")
	}
	w := newCLIWorld(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte("# A plan\n\n```goals\ngoal G1: It works\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, app, errs := w.kalka("open", "--print")
	if code != 0 || strings.Contains(app, "#") {
		t.Fatalf("%d %s%s", code, app, errs)
	}
	host := app[:strings.Index(app, "/?token=")]
	for _, cmd := range []string{"open", "view"} {
		if code, out, errs := w.kalka(cmd, dir, "--print"); code != 0 || !strings.HasPrefix(out, host) || !strings.Contains(out, "#/p/") {
			t.Errorf("%s: %d %s%s", cmd, code, out, errs)
		}
	}
	if page, _ := serves(t, "open", dir, "--print", "--standalone"); strings.HasPrefix(page, host) {
		t.Errorf("standalone is the app: %s", page)
	}
}
