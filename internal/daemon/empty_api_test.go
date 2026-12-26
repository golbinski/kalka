package daemon

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/golbinski/kalka/internal/core"
)

// With nothing to list, the API answers with empty lists, never null:
// apitest looks at every answer.
func TestEmptyAnswers(t *testing.T) {
	w := newWorld(t)
	a := w.node("ewa@example.org")
	c := NewClient(a.d.APIAddr(), a.d.Token())
	get := func(path string) {
		t.Helper()
		defer func() {
			if p := recover(); p != nil {
				t.Error(p)
			}
		}()
		if err := c.do(context.Background(), http.MethodGet, path, nil, nil); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	lists := []string{"blueprints", "seeds", "waiting", "domains", "transfers", "issues"}
	for _, p := range append([]string{"teams", "joins", "unread", "projects", "summary", "status", "settings", "plugins", "agents", "doctor", "update"}, lists...) {
		get("/api/" + p)
	}
	var team core.TeamView
	if err := c.do(context.Background(), http.MethodPost, "/api/teams", TeamRequest{Name: "lending"}, &team); err != nil {
		t.Fatal(err)
	}
	for _, p := range lists {
		get("/api/" + p + "?team=personal")
		get("/api/" + p + "?team=" + team.Team)
	}
	get("/api/teams")
	get("/api/teams/" + team.Team)
	get("/api/teams/" + team.Team + "/deps")
	get("/api/teams/" + team.Team + "/removal?email=" + url.QueryEscape("marek@example.org"))

	// Documents with nothing in them.
	os.MkdirAll(a.path("personal"), 0o755)
	a.write("personal/note.md", "# Note\n")
	a.write("personal/domain.md", "---\nkalka_kind: domain\nkalka_domain: loans\n---\n# Loans\n")
	waitFor(t, "the index", func() bool { return len(a.d.Store.List()) == 2 })
	for _, doc := range []string{"personal/note.md", "personal/domain.md"} {
		for _, p := range []string{"doc", "graph", "context", "what-if"} {
			get("/api/" + p + "?path=" + url.QueryEscape(doc))
		}
	}
	get("/api/domain-impact?path=" + url.QueryEscape("personal/domain.md"))
	get("/api/adopt/sources?path=" + url.QueryEscape("personal/domain.md"))
	get("/api/context?full=1&path=" + url.QueryEscape("personal/note.md"))
}
