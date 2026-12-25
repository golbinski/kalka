package daemon

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/agents"
	"github.com/golbinski/kalka/internal/agents/agentstest"
	"github.com/golbinski/kalka/skills"
)

// Settings, Agents: what the commands do, over the local API.
func TestAgentsAPI(t *testing.T) {
	a, tools := agentstest.New(t.TempDir(), "1.0.0", "claude", "kalka")
	d := &Daemon{opts: Options{Agents: a}}
	mux := http.NewServeMux()
	d.mountAgents(mux)
	call := func(method, path, body string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
		raw, _ := io.ReadAll(w.Body)
		return w.Code, string(raw)
	}
	state := func(method, path, body string) agents.State {
		t.Helper()
		code, raw := call(method, path, body)
		var s agents.State
		if err := json.Unmarshal([]byte(raw), &s); err != nil || code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", method, path, code, raw)
		}
		return s
	}
	if s := state("GET", "/api/agents", ""); s.Any() || len(tools.Ran) > 0 || len(s.Tools[0].Connect) != 2 {
		t.Errorf("before: %+v %v", s, tools.Ran)
	}
	if code, _ := call("PUT", "/api/agents", `{"check_after_edit": true}`); code != http.StatusConflict {
		t.Errorf("a setting with nothing connected: %d", code)
	}
	if code, raw := call("POST", "/api/agents/copilot/connect", ""); code != http.StatusBadGateway || !strings.Contains(raw, "copilot plugin install kalka@kalka") {
		t.Errorf("a tool that is not here: %d %s", code, raw)
	}
	if s := state("POST", "/api/agents/claude/connect", ""); s.Tools[0].State != agents.Connected || s.Checks {
		t.Errorf("connected: %+v", s)
	}
	if s := state("PUT", "/api/agents", `{"check_after_edit": true}`); !s.Checks {
		t.Errorf("checks: %+v", s)
	}
	if code, _ := call("PUT", "/api/agents", `{}`); code != http.StatusBadRequest {
		t.Errorf("no setting: %d", code)
	}
	if s := state("POST", "/api/agents/claude/disconnect", ""); s.Any() || s.Written != "" {
		t.Errorf("disconnected: %+v", s)
	}
	if code, _ := call("POST", "/api/agents/cursor/connect", ""); code != http.StatusNotFound {
		t.Errorf("another tool: %d", code)
	}
	if code, raw := call("GET", "/api/agents/guide", ""); code != http.StatusOK || raw != string(skills.Guide()) {
		t.Errorf("guide: %d", code)
	}
}
