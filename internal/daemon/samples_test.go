package daemon

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/golbinski/kalka/samples"
)

// The samples open as a project folder like any other, and a daemon of
// another version brings them up to date when it starts.
func TestOpenSamples(t *testing.T) {
	w := newWorld(t)
	old := ""
	n := w.node("ida@library.example", func(o *Options) {
		dir, err := samples.Unpack(o.ConfigDir)
		if err != nil {
			t.Fatal(err)
		}
		old = filepath.Join(dir, "dropped", "plan.md")
		if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(old, []byte("# Old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("a sample of another version stayed: %v", err)
	}
	c, ctx := NewClient(n.d.APIAddr(), n.d.Token()), context.Background()
	var r struct{ ID string }
	if err := c.do(ctx, http.MethodPost, "/api/samples", struct{}{}, &r); err != nil {
		t.Fatal(err)
	}
	if l := n.d.Projects(); len(l) != 1 || l[0].ID != r.ID || l[0].Name != "samples" {
		t.Fatalf("%+v, want %s", l, r.ID)
	}
	var st struct{ Project struct{ Samples bool } }
	if err := c.do(ctx, http.MethodGet, "/p/"+r.ID+"/api/status", nil, &st); err != nil || !st.Project.Samples {
		t.Fatalf("the page does not know the samples: %v", err)
	}
	var docs []struct{ Rel string }
	if err := c.do(ctx, http.MethodGet, "/p/"+r.ID+"/api/blueprints?team=project", nil, &docs); err != nil || len(docs) < 20 {
		t.Fatalf("%d documents, %v", len(docs), err)
	}
	if _, err := os.Stat(filepath.Join(n.folder, "personal", "samples")); !os.IsNotExist(err) {
		t.Fatalf("something is in Personal: %v", err)
	}
}
