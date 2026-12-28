package daemon

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golbinski/kalka/internal/api"
	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/store"
)

// projectFolder copies the sample library into a temporary project
// folder, with a README beside it that is no kalka document and a plan
// whose only key is its domain pin.
func projectFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join("..", "..", "samples", "library")
	ents, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		raw, _ := os.ReadFile(filepath.Join(src, e.Name()))
		os.WriteFile(filepath.Join(dir, e.Name()), raw, 0o644)
	}
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# The library service\n\nHow to build it.\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "area-domain.md"), []byte("---\nkalka_kind: domain\nkalka_domain: area\nkalka_version: 1\n---\n# Area\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "area-plan.md"), []byte("---\nkalka_parent: any/area@v1\n---\n# On the area\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "notices.md"), []byte("---\nkalka_parent: team-lending/library@v1\n---\n# Hold notices\n"), 0o644)
	return dir
}

var changing = regexp.MustCompile(`"((?:POST|PUT|PATCH|DELETE) /api/[^"]+)"`)

// changingRoutes are the API's routes other than GET, as the code of this
// package names them.
func changingRoutes(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	var out []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range changing.FindAllStringSubmatch(string(raw), -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// listing is every file and folder in dir, each file with its content.
func listing(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, _ error) error {
		rel, _ := filepath.Rel(dir, p)
		raw, _ := os.ReadFile(p)
		out = append(out, rel+"\n"+string(raw))
		return nil
	})
	return out
}

// A project folder is read, never written (spec 14.1): its page lists
// kalka's documents only, shows each to a reader, refuses every change
// with read-only, and leaves the folder as it was.
//
// kalka: kalka.projects#reads-only, kalka.projects#writes-refused, kalka.projects#no-identity, kalka.projects#kalka-documents-only
func TestProjectFolder(t *testing.T) {
	dir := projectFolder(t)
	before := listing(t, dir)
	p, err := NewProject(ProjectOptions{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.ServeProject(ctx, ln); close(done) }()
	defer func() { cancel(); <-done }()
	base := "http://" + ln.Addr().String()
	call := func(method, path, body string, out any) int {
		req, _ := http.NewRequest(method, base+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.Token())
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				t.Fatalf("%s %s: %v %s", method, path, err, raw)
			}
		}
		return resp.StatusCode
	}

	var st core.Status
	if call("GET", "/api/status", "", &st); st.Project == nil || st.Project.Name != filepath.Base(p.ProjectInfo().Dir) || st.Email != "" {
		t.Fatalf("status %+v", st)
	}
	var list []store.Info
	call("GET", "/api/blueprints?team=personal", "", &list)
	var names []string
	for _, in := range list {
		names = append(names, filepath.Base(in.Path))
	}
	if got := strings.Join(names, " "); strings.Contains(got, "README") || !strings.Contains(got, "holds-on-return.md") || !strings.Contains(got, "notices.md") {
		t.Fatalf("list %s", got)
	}
	var doc core.DocView
	if code := call("GET", "/api/doc?path=holds-on-return.md", "", &doc); code != 200 || doc.Role != core.RoleReader || doc.Scope != core.ScopeProject || doc.Team != nil {
		t.Fatalf("doc %d %s %s", code, doc.Role, doc.Scope)
	}
	if doc.Plan == nil {
		t.Error("the plan graph is read in a project folder too")
	}
	// A domain document naming no team answers a pin of any team.
	var on core.DocView
	if call("GET", "/api/doc?path=area-plan.md", "", &on); len(on.DomainRefs) != 1 || !on.DomainRefs[0].Held {
		t.Errorf("a team-less domain is not found for the pin: %+v", on.DomainRefs)
	}
	var e api.Problem
	if code := call("POST", "/api/entries", `{"path":"holds-on-return.md","anchor":"","body":"x"}`, &e); code != http.StatusForbidden || e.Kind != core.KindReadOnly {
		t.Fatalf("comment: %d %+v", code, e)
	}
	if !strings.Contains(e.Error, "change its documents in the repository") {
		t.Errorf("the refusal does not say where to change it: %q", e.Error)
	}
	// So is every other request of the API that could change something.
	routes := changingRoutes(t)
	if len(routes) < 40 {
		t.Fatalf("only %d routes found", len(routes))
	}
	for _, r := range routes {
		method, path, _ := strings.Cut(r, " ")
		if path == openExternal {
			continue
		}
		var e api.Problem
		if code := call(method, path, "{}", &e); code != http.StatusForbidden || e.Kind != core.KindReadOnly {
			t.Errorf("%s: %d %+v", r, code, e)
		}
	}
	if code := call("POST", "/api/projects", `{"dir":"/"}`, &e); code != http.StatusForbidden {
		t.Fatalf("a project page opens no other: %d", code)
	}
	if after := listing(t, dir); strings.Join(after, "\n") != strings.Join(before, "\n") {
		t.Fatalf("the folder changed:\n%v\n%v", before, after)
	}
	// With no configuration directory, nothing lands in the working
	// directory either.
	if _, err := os.Stat(core.ReadFile); err == nil {
		os.Remove(core.ReadFile)
		t.Fatal("read marks were written to the working directory")
	}
}

// The daemon answers for a project folder opened from the app under a path
// of its own, remembers the folders latest first, and forgets one on
// request (spec 14.1). A folder's path reads that folder and nothing else,
// refuses every change, and no other path reads the folder.
//
// kalka: kalka.projects#reads-only, kalka.projects#writes-refused, kalka.projects#own-place
func TestDaemonOpensProjects(t *testing.T) {
	defer func(d time.Duration) { projectAlive = d }(projectAlive)
	projectAlive = 20 * time.Millisecond
	n := newWorld(t).node("ida@library.example")
	os.MkdirAll(filepath.Join(n.folder, "personal"), 0o755)
	os.WriteFile(filepath.Join(n.folder, "personal", "holds-on-return.md"), []byte("# Mine\n"), 0o644)
	os.WriteFile(filepath.Join(n.folder, "holds-on-return.md"), []byte("# Mine too\n"), 0o644)
	a, b := projectFolder(t), projectFolder(t)
	before := listing(t, a)
	call := func(method, path string, out any) int {
		t.Helper()
		// As written: the client cleans no path, and follows nothing.
		req := &http.Request{Method: method, URL: &url.URL{Scheme: "http", Host: n.d.APIAddr(), Opaque: path},
			Header: http.Header{"Authorization": {"Bearer " + n.d.Token()}}, Body: io.NopCloser(strings.NewReader(`{"path":"holds-on-return.md","body":"x"}`))}
		resp, err := http.DefaultTransport.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if out != nil {
			json.NewDecoder(resp.Body).Decode(out)
		}
		return resp.StatusCode
	}

	id, err := n.d.OpenProject(a)
	if err != nil || id == "" {
		t.Fatalf("%q %v", id, err)
	}
	if again, _ := n.d.OpenProject(a); again != id {
		t.Fatalf("another id: %s %s", id, again)
	}
	other, _ := n.d.OpenProject(b)
	ps := n.d.Projects()
	if len(ps) != 2 || ps[0].ID != other || ps[1].ID != id {
		t.Fatalf("projects %+v", ps)
	}
	var st core.Status
	if call("GET", "/p/"+id+"/api/status", &st); st.Project == nil || st.Project.Name != filepath.Base(a) || st.Email != "" {
		t.Fatalf("status %+v", st)
	}
	if st = (core.Status{}); call("GET", "/api/status", &st) != 200 || st.Project != nil || st.Email == "" {
		t.Fatalf("the teams' status %+v", st)
	}

	// The same path is another document on each side.
	var doc core.DocView
	if call("GET", "/p/"+id+"/api/doc?path=holds-on-return.md", &doc); doc.Role != core.RoleReader || strings.HasPrefix(doc.Title, "Mine") {
		t.Fatalf("the folder's document: %q %q", doc.Title, doc.Role)
	}
	if call("GET", "/api/doc?path=holds-on-return.md", &doc); doc.Title != "Mine too" {
		t.Fatalf("the teams' document: %q", doc.Title)
	}
	// Neither side reads the other's, by an absolute path or with "..".
	up, _ := filepath.Rel(a, filepath.Join(n.folder, "holds-on-return.md"))
	down, _ := filepath.Rel(n.folder, filepath.Join(a, "holds-on-return.md"))
	for _, p := range []string{
		"/p/" + id + "/api/doc?path=" + url.QueryEscape(filepath.Join(n.folder, "holds-on-return.md")),
		"/p/" + id + "/api/doc?path=" + url.QueryEscape(up),
		"/p/" + id + "/api/doc?path=" + url.QueryEscape(filepath.Join(b, "holds-on-return.md")),
		"/api/doc?path=" + url.QueryEscape(filepath.Join(a, "holds-on-return.md")),
		"/api/doc?path=" + url.QueryEscape(down),
		"/p/" + id + "/../../api/teams",
		"/p/" + id + "/api/../../../api/teams",
		"/p/" + id + "/%2e%2e/%2e%2e/api/teams",
		"/p/" + id + "/api/../../" + other + "/api/status",
		"/p//" + id + "/api/status",
		"/p/" + id + "/api/teams",
		"/p/" + id,
		"/p/" + id + "/",
		"/p/../api/teams",
	} {
		if code := call("GET", p, nil); code != http.StatusNotFound {
			t.Errorf("%s: %d", p, code)
		}
	}
	// No change, whatever the daemon itself offers.
	for _, r := range changingRoutes(t) {
		method, path, _ := strings.Cut(r, " ")
		var e api.Problem
		if code := call(method, "/p/"+id+path, &e); code != http.StatusForbidden || e.Kind != core.KindReadOnly {
			t.Errorf("%s: %d %+v", r, code, e)
		}
	}
	if code := call("POST", "/p/"+id+"/../../api/pause", nil); code != http.StatusNotFound || n.d.Paused() {
		t.Errorf("pause through a folder's path: %d", code)
	}
	if after := listing(t, a); strings.Join(after, "\n") != strings.Join(before, "\n") {
		t.Error("the folder changed")
	}

	// Without the token there is nothing to read.
	resp, err := http.Get("http://" + n.d.APIAddr() + "/p/" + id + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("without the token: %d", resp.StatusCode)
	}

	// A folder that goes ends its page's stream, says so, and is read again
	// when it is back.
	req, _ := http.NewRequest("GET", "http://"+n.d.APIAddr()+"/p/"+id+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+n.d.Token())
	stream, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	if err := os.RemoveAll(a); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { io.Copy(io.Discard, stream.Body); close(ended) }()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream of a folder that is gone goes on")
	}
	var e api.Problem
	if code := call("GET", "/p/"+id+"/api/status", &e); code != http.StatusGone || e.Kind != core.KindProjectGone {
		t.Fatalf("gone: %d %+v", code, e)
	}
	if ps := n.d.Projects(); !ps[1].Missing || ps[0].Missing {
		t.Fatalf("projects %+v", ps)
	}
	os.MkdirAll(a, 0o755)
	os.WriteFile(filepath.Join(a, "back.md"), []byte("---\nkalka_kind: seed\n---\n# Back\n"), 0o644)
	if call("GET", "/p/"+id+"/api/doc?path=back.md", &doc); doc.Title != "Back" {
		t.Fatalf("back again: %q", doc.Title)
	}

	if err := n.d.ForgetProject(ps[1].Dir); err != nil || len(n.d.Projects()) != 1 {
		t.Fatalf("forget: %v %+v", err, n.d.Projects())
	}
	if code := call("GET", "/p/"+id+"/api/status", &e); code != http.StatusNotFound || e.Kind != core.KindProjectUnknown {
		t.Fatalf("forgotten: %d %+v", code, e)
	}
	if _, err := n.d.OpenProject(filepath.Join(b, "holds-on-return.md")); err == nil {
		t.Fatal("a file is no project folder")
	}
}

// A browser sends a host's cookies to every port, so opening one page must
// not replace the sign-in of another: the main page, and project folders
// served on their own by `kalka view`, whose tokens differ (the invariant
// own-cookie of design/blueprints/project-folders).
func TestPagesKeepTheirSignIn(t *testing.T) {
	n := newWorld(t).node("ida@library.example")
	alone := func() string {
		p, err := NewProject(ProjectOptions{Dir: projectFolder(t)})
		if err != nil {
			t.Fatal(err)
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { p.ServeProject(ctx, ln); close(done) }()
		t.Cleanup(func() { cancel(); <-done })
		return "http://" + ln.Addr().String() + "/?token=" + p.Token()
	}

	jar, _ := cookiejar.New(nil) // like a browser's: one set for all ports
	browser := &http.Client{Jar: jar}
	pages := []struct{ name, url string }{
		{"the main page", n.d.URL()},
		{"a folder on its own", alone()},
		{"another", alone()},
	}
	for i := range 2 * len(pages) { // each opened again after all the others
		pg := pages[i%len(pages)]
		resp, err := browser.Get(pg.url)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		for _, other := range pages[:min(i+1, len(pages))] {
			base, _, _ := strings.Cut(other.url, "?")
			resp, err := browser.Get(base + "api/status")
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("opening %s signed out %s: %d", pg.name, other.name, resp.StatusCode)
			}
		}
	}
}
