package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/identity"
)

// The Trash over the API, and the setting that asks before copies go.
func TestTrashAPI(t *testing.T) {
	n := newWorld(t).node("ewa@library.example", func(o *Options) { o.CopiesDir = filepath.Join(o.ConfigDir, "copies") })
	c, _ := Connect(n.cfgDir)
	ctx := context.Background()
	draft := filepath.Join(n.folder, "personal", "holds.md")
	os.MkdirAll(filepath.Dir(draft), 0o755)
	if err := os.WriteFile(draft, []byte("# Hold notices\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	until := func(what string, done func() bool) {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); !done(); time.Sleep(50 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal(what)
			}
		}
	}
	until("no copy", func() bool {
		found, _ := filepath.Glob(filepath.Join(n.cfgDir, "copies", "*", "now", "personal", "holds.md"))
		return len(found) == 1
	})
	os.Remove(draft)
	var items []core.TrashItem
	until("not in the trash", func() bool { items, _ = c.Trash(ctx, "personal"); return len(items) == 1 })
	if txt, err := c.TrashText(ctx, items[0].ID); err != nil || txt.Text != "# Hold notices\n" {
		t.Fatalf("%+v %v", txt, err)
	}

	off, seven := "off", "7"
	if s, err := c.Settings(ctx); err != nil || *s.KeepCopies != "30" {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := c.ApplySettings(ctx, Settings{KeepCopies: &seven}); err != nil {
		t.Fatalf("nothing is older than seven days: %v", err)
	}
	if _, err := c.ApplySettings(ctx, Settings{KeepCopies: &off}); core.KindOf(err) != core.KindNeedsYes && !strings.Contains(err.Error(), "removes 1 copy") {
		t.Fatalf("not asked: %v", err)
	}
	if _, err := c.TrashRestore(ctx, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(draft); string(raw) != "# Hold notices\n" {
		t.Fatalf("restored %q", raw)
	}
	s, err := c.ApplySettings(ctx, Settings{KeepCopies: &off, Yes: true})
	if err != nil || *s.KeepCopies != "off" {
		t.Fatalf("%+v %v", s, err)
	}
	if st, _ := LoadState(n.cfgDir); st.KeepDays() != core.KeepOff {
		t.Fatal("not kept across a restart")
	}
}

// The page of a computer whose key is gone answers for nothing else.
func TestKeyGoneHandler(t *testing.T) {
	dir := t.TempDir()
	done := make(chan struct{}, 1)
	var port string
	hs := httptest.NewServer(KeyGoneHandler("tok", func() string { return port }, dir, "", &config.Config{Email: "ewa@library.example", Folder: dir}, done))
	defer hs.Close()
	u, _ := url.Parse(hs.URL)
	port = u.Port()
	do := func(method, path, body string) (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(method, hs.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer tok")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var v map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&v)
		return resp.StatusCode, v
	}
	if code, v := do("GET", "/api/status", ""); code != 200 || v["key_gone"] != true || v["teams"] == nil {
		t.Fatalf("%d %v", code, v)
	}
	if code, _ := do("GET", "/api/teams", ""); code != http.StatusServiceUnavailable {
		t.Fatalf("teams: %d", code)
	}
	if code, _ := do("POST", "/api/key", `{"key":"a letter"}`); code != http.StatusBadRequest {
		t.Fatalf("not a key: %d", code)
	}
	if _, err := identity.LoadKey(dir); err == nil {
		t.Fatal("a key was made")
	}
	if code, _ := do("POST", "/api/key", `{"new":true}`); code != 200 || len(done) != 1 {
		t.Fatalf("new key: %d", code)
	}
	if _, err := identity.LoadKey(dir); err != nil {
		t.Fatal(err)
	}
}
