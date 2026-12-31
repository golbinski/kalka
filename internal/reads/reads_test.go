package reads

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/core"
)

// The page asks by method and address, with no web server between.
//
// kalka: kalka.projects#writes-refused
func TestAnswer(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lend a book.md"), []byte("---\nkalka_kind: blueprint\n---\n# Lend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := core.OpenProject(dir, core.Options{ConfigDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	a := API{Node: n, About: About{Version: "1.2.3"}}
	for _, x := range []struct {
		method, address string
		status          int
		body            string
	}{
		{"GET", "/api/about", 200, `"version":"1.2.3"`},
		{"HEAD", "/api/blueprints", 200, `"title":"Lend"`},
		{"GET", "/api/doc?path=lend%20a%20book.md", 200, `"title":"Lend"`},
		{"GET", "/api/doc?path=lend%20a%20book.md&v=x", 400, "version number"},
		{"GET", "/api/doc?path=none.md", 404, `"error"`},
		{"GET", "/api/nothing", 404, "no such API endpoint"},
		{"GET", "%zz", 400, `"error"`},
		{"POST", "/api/about", 403, `"kind":"read-only"`},
		{"DELETE", "/api/doc?path=lend%20a%20book.md", 403, `"kind":"read-only"`},
	} {
		got := a.Answer(t.Context(), x.method, x.address)
		if got.Status != x.status || !strings.Contains(string(got.JSON()), x.body) {
			t.Errorf("%s %s: %d %.200s", x.method, x.address, got.Status, got.JSON())
		}
	}
}
