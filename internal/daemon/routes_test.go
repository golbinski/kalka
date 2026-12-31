package daemon

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/reads"
)

// apiRoutes are the routes of the local API (spec 13).
const apiRoutes = `
/api/
DELETE /api/invites/{id}
DELETE /api/joins/{id}
DELETE /api/plugins/{scheme}/settings
GET /api/about
GET /api/adopt/sources
GET /api/agents
GET /api/agents/guide
GET /api/blueprints
GET /api/context
GET /api/copies
GET /api/copies/text
GET /api/doc
GET /api/doctor
GET /api/domain-edits
GET /api/domain-impact
GET /api/domains
GET /api/events
GET /api/graph
GET /api/issues
GET /api/joins
GET /api/link/plans
GET /api/plugins
GET /api/plugins/{scheme}/settings
GET /api/projects
GET /api/rules
GET /api/seeds
GET /api/settings
GET /api/status
GET /api/summary
GET /api/teams
GET /api/trash
GET /api/trash/text
POST /api/copies/restore
POST /api/folder/look
POST /api/folder/use
POST /api/implemented
POST /api/implemented-for
POST /api/ticket
POST /api/trash/delete
POST /api/trash/restore
GET /api/teams/{team}
GET /api/teams/{team}/deps
GET /api/teams/{team}/removal
GET /api/transfers
GET /api/unread
GET /api/update
GET /api/waiting
GET /api/what-if
POST /api/adopt
POST /api/agents/{tool}/+verb
POST /api/approve
POST /api/archive
POST /api/backlink
POST /api/delete
POST /api/entries
POST /api/export
POST /api/found
POST /api/handoff
POST /api/joins
POST /api/joins/preview
POST /api/link
POST /api/meta
POST /api/open-external
POST /api/open-folder
POST /api/pause
POST /api/pick-folder
POST /api/plugins/{scheme}/refresh
POST /api/projects
POST /api/promote
POST /api/propose
POST /api/publish
POST /api/read
POST /api/reassign
POST /api/release
POST /api/rendezvous
POST /api/resume
POST /api/samples
POST /api/seeds
POST /api/shutdown
POST /api/teams
POST /api/teams/{team}/invites
POST /api/teams/{team}/owners
POST /api/teams/{team}/remove
POST /api/teams/{team}/replicate
POST /api/track
POST /api/transfers
POST /api/transfers/{id}/{action}
POST /api/ui/show
POST /api/update/check
POST /api/update/install
POST /api/waiting/seen
PUT /api/agents
PUT /api/plugins/{scheme}/settings
PUT /api/settings
`

// setupRoutes are those before kalka is set up.
const setupRoutes = `
/api/
GET /api/status
POST /api/joins/preview
POST /api/pick-folder
POST /api/setup
`

// keyRoutes are those of a computer whose key is gone.
const keyRoutes = `
/api/
GET /api/status
POST /api/key
`

func routeList(s string) []string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	slices.Sort(l)
	return l
}

// No route gets lost, and none comes unnoticed: the lists above are what the
// code registers, and each route is served under its own pattern.
func TestRoutes(t *testing.T) {
	inCode := map[string][]string{}
	var files []*ast.File
	for _, dir := range []string{".", "../api"} {
		pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(f fs.FileInfo) bool { return !strings.HasSuffix(f.Name(), "_test.go") }, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pkgs {
			files = slices.AppendSeq(files, maps.Values(p.Files))
		}
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			// A project's page has none of its own (TestProjectFolder).
			if !ok || fn.Name.Name == "projectRoutes" {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 2 {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "HandleFunc" || sel.Sel.Name == "Handle") {
					of := fn.Name.Name
					if of != "SetupHandler" && of != "KeyGoneHandler" {
						of = "daemon"
					}
					inCode[of] = append(inCode[of], pattern(call.Args[0]))
				}
				return true
			})
		}
	}
	// The reads are a list that a page in a browser is answered from too.
	inCode["daemon"] = slices.DeleteFunc(inCode["daemon"], func(p string) bool { return p == "GET ?" })
	for _, r := range (reads.API{}).Routes() {
		inCode["daemon"] = append(inCode["daemon"], "GET "+r.Path)
	}
	for of, want := range map[string][]string{"daemon": routeList(apiRoutes), "SetupHandler": routeList(setupRoutes), "KeyGoneHandler": routeList(keyRoutes)} {
		slices.Sort(inCode[of])
		if !slices.Equal(inCode[of], want) {
			t.Errorf("%s: the code registers\n%s\nthe list has\n%s", of, strings.Join(inCode[of], "\n"), strings.Join(want, "\n"))
		}
	}

	w := newWorld(t)
	mux := w.node("ewa@example.org").d.routes()
	for _, p := range routeList(apiRoutes) {
		method, path, ok := strings.Cut(p, " ")
		if !ok {
			method, path = http.MethodGet, p
		}
		for _, verb := range []string{"connect", "disconnect"} {
			r := httptest.NewRequest(method, strings.ReplaceAll(strings.NewReplacer("{", "", "}", "").Replace(path), "+verb", verb), nil)
			want := strings.ReplaceAll(p, "+verb", verb)
			if _, got := mux.Handler(r); got != want {
				t.Errorf("%s is served as %q", want, got)
			}
		}
	}
}

// pattern is the pattern a route is registered with; a variable in it is
// written +name.
func pattern(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.BasicLit:
		s, _ := strconv.Unquote(e.Value)
		return s
	case *ast.BinaryExpr:
		return pattern(e.X) + pattern(e.Y)
	case *ast.Ident:
		return "+" + e.Name
	}
	return "?"
}
