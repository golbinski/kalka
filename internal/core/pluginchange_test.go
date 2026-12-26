package core

import (
	"sync/atomic"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/resolve"
)

// forgetful has a plugin for every scheme and counts what it forgets.
type forgetful struct {
	*fakeTracker
	forgets atomic.Int32
}

func (g *forgetful) Find(string) (string, error) { return "/x/kalka-plugin-any", nil }
func (g *forgetful) Forget(string)               { g.forgets.Add(1) }

func TestPluginChangedTellsThePageOnce(t *testing.T) {
	_, ns := teamOfN(t, "depot@parcels.example")
	n := ns[0]
	g := &forgetful{fakeTracker: newTracker(true)}
	n.usePlugins(g)
	doc, err := bp.Parse([]byte("# Plan\n"))
	if err != nil {
		t.Fatal(err)
	}
	look := func() map[string]resolve.RefView { return n.d.refs.Lookup(doc, []string{"gh:x", "jira:x"}, nil) }
	waitFor(t, "both references", func() bool { v := look(); return !v["gh:x"].Pending && !v["jira:x"].Pending })
	events, stop := n.d.bus.Subscribe()
	defer stop()
	n.d.PluginChanged("jira")
	if g.forgets.Load() != 1 {
		t.Fatalf("host forgot %d times", g.forgets.Load())
	}
	v := look() // what is dropped is asked for again
	if !v["jira:x"].Pending {
		t.Fatal("jira reference kept")
	}
	if v["gh:x"].Pending {
		t.Fatal("gh reference dropped")
	}
	got := map[string]int{}
	for timeout := time.After(300 * time.Millisecond); ; {
		select {
		case e := <-events:
			if m, ok := e.Data.(map[string]string); ok && m["scheme"] == "jira" {
				got[e.Type]++
			}
			continue
		case <-timeout:
		}
		break
	}
	if got["issues"] != 1 || got["refs"] != 1 || got["plugins"] != 1 || len(got) != 3 {
		t.Fatalf("events %v", got)
	}
}
