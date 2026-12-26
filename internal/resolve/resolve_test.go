package resolve

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/plugin"
)

// tracker is an issue tracker plugin for jira with one issue.
type tracker struct{ caps plugin.Capabilities }

func newTracker(hierarchy bool) *tracker {
	return &tracker{caps: plugin.Capabilities{Resolve: true, Issue: &plugin.IssueCaps{Meta: true, Hierarchy: hierarchy}}}
}

func (f *tracker) Find(scheme string) (string, error) {
	if scheme != "jira" {
		return "", plugin.ErrNotFound
	}
	return "/x/kalka-plugin-jira", nil
}
func (f *tracker) Installed() []string { return []string{"jira"} }
func (f *tracker) Forget(string)       {}
func (f *tracker) Capabilities(context.Context, string) (*plugin.Description, error) {
	return &plugin.Description{Protocol: plugin.Protocol, Name: "jira", Schemes: []string{"jira"}, Capabilities: f.caps}, nil
}
func (f *tracker) Resolve(_ context.Context, _ string, _ map[string]any, refs []plugin.Ref) []plugin.Result {
	out := make([]plugin.Result, len(refs))
	for i, r := range refs {
		out[i] = plugin.Result{Ref: r.Ref, Error: "not resolved"}
	}
	return out
}
func (f *tracker) IssueMeta(_ context.Context, _ string, issues []string) ([]plugin.IssueMeta, error) {
	out := make([]plugin.IssueMeta, len(issues))
	for i, is := range issues {
		out[i] = plugin.IssueMeta{Issue: is, OK: true, Title: "Redelivery after a failed attempt"}
	}
	return out, nil
}
func (f *tracker) Export(context.Context, string, plugin.ExportRequest) (*plugin.ExportResult, error) {
	return nil, plugin.ErrNotFound
}

// gatedTracker answers issue_meta only when let through, so a settings
// change can land while a fetch is in flight.
type gatedTracker struct {
	*tracker
	gate  chan struct{}
	asked chan struct{}
}

func (g *gatedTracker) IssueMeta(ctx context.Context, scheme string, issues []string) ([]plugin.IssueMeta, error) {
	g.asked <- struct{}{}
	<-g.gate
	return g.tracker.IssueMeta(ctx, scheme, issues)
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited for %s", what)
		}
	}
}

func TestForgetSchemeDropsOnlyThatScheme(t *testing.T) {
	dir := t.TempDir()
	tr := newTracker(true)
	c := NewIssues(tr, time.Now, dir, nil)
	c.mu.Lock()
	c.entries["other\x00X-1"] = &issueEntry{Meta: &plugin.IssueMeta{Issue: "X-1", OK: true, Title: "kept"}, Fetched: time.Now()}
	c.mu.Unlock()
	ref, _ := bp.ParseIssue("jira:DEV-123")
	waitFor(t, "the fetch", func() bool {
		c.Lookup([]bp.IssueRef{ref}, nil)
		c.mu.Lock()
		defer c.mu.Unlock()
		e := c.entries["jira\x00DEV-123"]
		return e != nil && e.Meta != nil
	})
	c.Summary(nil)
	waitFor(t, "the summary", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.all != nil })

	c.ForgetScheme("jira")
	c.mu.Lock()
	_, jira := c.entries["jira\x00DEV-123"]
	_, other := c.entries["other\x00X-1"]
	_, caps := c.caps["jira"]
	all := c.all
	c.mu.Unlock()
	if jira || !other || caps || all != nil {
		t.Fatalf("jira %v other %v caps %v summary %v", jira, other, caps, all)
	}
	raw, err := os.ReadFile(filepath.Join(dir, IssuesFile))
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]json.RawMessage
	_ = json.Unmarshal(raw, &saved)
	if _, ok := saved["jira\x00DEV-123"]; ok || saved["other\x00X-1"] == nil || strings.Contains(string(raw), "Redelivery") {
		t.Fatalf("on disk: %s", raw)
	}
}

func TestFetchAcrossAChangeStoresNothing(t *testing.T) {
	g := &gatedTracker{tracker: newTracker(true), gate: make(chan struct{}), asked: make(chan struct{}, 4)}
	c := NewIssues(g, time.Now, t.TempDir(), nil)
	ref, _ := bp.ParseIssue("jira:DEV-123")
	// Capabilities first, so the next lookup fetches.
	c.Lookup([]bp.IssueRef{ref}, nil)
	waitFor(t, "capabilities", func() bool { c.mu.Lock(); defer c.mu.Unlock(); _, ok := c.caps["jira"]; return ok })
	done := make(chan struct{}, 4)
	c.Lookup([]bp.IssueRef{ref}, func() { done <- struct{}{} })
	<-g.asked
	c.ForgetScheme("jira") // the settings change while the tracker is asked
	close(g.gate)
	<-done
	c.mu.Lock()
	e := c.entries["jira\x00DEV-123"]
	inflight := c.inflight["jira\x00DEV-123"]
	c.mu.Unlock()
	if e != nil || inflight {
		t.Fatalf("stored %+v, inflight %v", e, inflight)
	}

	// The same for references.
	rc := NewRefs(newTracker(false), time.Now)
	doc, err := bp.Parse([]byte("# Plan\n\nSee jira:DEV-123.\n"))
	if err != nil {
		t.Fatal(err)
	}
	rdone := make(chan struct{}, 1)
	rc.Lookup(doc, []string{"jira:DEV-123"}, func() { rdone <- struct{}{} })
	rc.ForgetScheme("jira")
	<-rdone
	rc.mu.Lock()
	n := len(rc.entries)
	rc.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d references stored across a change", n)
	}
}
