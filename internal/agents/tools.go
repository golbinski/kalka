package agents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/golbinski/kalka/internal/name"
)

// Tool is one of the tools that kalka connects.
type Tool struct {
	ID   string // its program too
	Name string
	// disconnect are the commands that take kalka out.
	disconnect [][]string
}

const pluginRef = name.Product + "@" + name.Product

// Tools are the tools, in the order they are shown.
var Tools = []Tool{
	{ID: "claude", Name: "Claude Code", disconnect: [][]string{{"plugin", "uninstall", pluginRef}, {"plugin", "marketplace", "remove", name.Product}}},
	// Its uninstall only turns the plugin off and leaves that in the
	// settings; this takes out both.
	{ID: "copilot", Name: "Copilot CLI", disconnect: [][]string{{"plugin", "marketplace", "remove", name.Product, "--force"}}},
}

// ToolByID finds a tool.
func ToolByID(id string) (Tool, bool) {
	i := slices.IndexFunc(Tools, func(t Tool) bool { return t.ID == id })
	if i < 0 {
		return Tool{}, false
	}
	return Tools[i], true
}

func (a *Agents) connectArgs(Tool) [][]string {
	return [][]string{{"plugin", "marketplace", "add", a.Dir()}, {"plugin", "install", pluginRef}}
}

// line is a command as a person types it.
func line(program string, args []string) string {
	out := []string{program}
	for _, a := range args {
		if strings.ContainsAny(a, " \t'\"$&()") {
			if runtime.GOOS == "windows" {
				a = `"` + a + `"`
			} else {
				a = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
			}
		}
		out = append(out, a)
	}
	return strings.Join(out, " ")
}

func lines(t Tool, all [][]string) []string {
	var out []string
	for _, args := range all {
		out = append(out, line(t.ID, args))
	}
	return out
}

// States of a tool.
const (
	NotFound     = "not-found"
	NotConnected = "not-connected"
	Connected    = "connected"
	// Unknown: the tool did not say. Problem has its message.
	Unknown = "unknown"
)

// ToolState is a tool as kalka finds it.
type ToolState struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	State   string `json:"state"`
	Problem string `json:"problem,omitempty"`
	// Connect and Disconnect are the commands kalka runs, as a person
	// types them.
	Connect    []string `json:"connect"`
	Disconnect []string `json:"disconnect"`
}

// State is everything `kalka agents` shows.
type State struct {
	Tools  []ToolState `json:"tools"`
	Folder string      `json:"folder"`
	// Written is the version of the kalka that wrote the folder, "" when
	// there is none.
	Written string `json:"folder_version,omitempty"`
	Checks  bool   `json:"check_after_edit"`
	OnPath  bool   `json:"on_path"`
	// Problem and Fix say what is wrong with the folder or the PATH while
	// a tool is connected.
	Problem string `json:"problem,omitempty"`
	Fix     string `json:"fix,omitempty"`
}

// Any reports whether a tool is connected.
func (s State) Any() bool {
	return slices.ContainsFunc(s.Tools, func(t ToolState) bool { return t.State == Connected })
}

// State asks the tools. Before anything was connected it runs none of
// them: it only looks whether they are there.
func (a *Agents) State() State {
	failed := a.Refresh()
	s := State{Folder: a.Dir(), Written: a.written(), Checks: a.checks(), Tools: make([]ToolState, len(Tools))}
	ask := a.exists() || len(a.recorded()) > 0
	var wg sync.WaitGroup
	for i, t := range Tools {
		wg.Go(func() { s.Tools[i] = a.stateOf(t, ask) })
	}
	wg.Wait()
	_, err := a.Find(name.Binary)
	s.OnPath = err == nil
	if !s.Any() {
		return s
	}
	switch {
	case s.Written == "":
		s.Problem = "the agent folder " + s.Folder + " is missing or not whole"
		s.Fix = a.reconnect(s)
	case a.behind(s.Written):
		s.Problem = fmt.Sprintf("the agent folder is of kalka %s, and this is %s", s.Written, a.Version)
		if failed != nil {
			s.Problem += ": " + failed.Error()
		}
		s.Fix = a.reconnect(s)
	case !s.OnPath:
		s.Problem = "agents run `" + name.Binary + "`, and it is not on your PATH"
		s.Fix = PathFix()
	}
	return s
}

func (a *Agents) reconnect(s State) string {
	i := slices.IndexFunc(s.Tools, func(t ToolState) bool { return t.State == Connected })
	return "run `" + name.Binary + " agents connect " + s.Tools[i].ID + "`"
}

// PathFix says how to put kalka on the PATH.
func PathFix() string {
	exe, err := os.Executable()
	if err != nil {
		exe = name.Binary
	}
	return pathFix(runtime.GOOS, exe)
}

func pathFix(goos, exe string) string {
	if goos == "windows" {
		return "run `" + line(exe, []string{"path", "add"}) + "`, then open a new terminal"
	}
	return "link it into a folder on your PATH, such as `" + line("ln", []string{"-s", exe, "/usr/local/bin/" + name.Binary}) + "`"
}

func (a *Agents) stateOf(t Tool, ask bool) ToolState {
	s := ToolState{ID: t.ID, Name: t.Name, State: NotConnected, Connect: lines(t, a.connectArgs(t)), Disconnect: lines(t, t.disconnect)}
	path, err := a.Find(t.ID)
	if err != nil {
		s.State = NotFound
		return s
	}
	if !ask {
		return s
	}
	h, err := a.held(path)
	switch {
	case err != nil:
		s.State, s.Problem = Unknown, err.Error()
	case h.plugin && h.ours:
		s.State = Connected
		if h.off {
			s.Problem = "turned off in " + t.Name
		}
	}
	return s
}

// holding is what a tool has of kalka: the plugin, whether it is turned
// off, the marketplace, and whether that is this agent folder.
type holding struct{ plugin, off, marketplace, ours bool }

// held asks a tool. Both list as JSON: Claude Code with the id
// kalka@kalka, Copilot CLI with the name and the marketplace apart.
func (a *Agents) held(path string) (holding, error) {
	var h holding
	var plugins []struct {
		ID, Name, Marketplace string
		Enabled               *bool
	}
	if err := a.list(path, &plugins, "plugin", "list", "--json"); err != nil {
		return h, err
	}
	for _, p := range plugins {
		if p.ID == pluginRef || p.Name == name.Product && p.Marketplace == name.Product {
			h.plugin = true
			h.off = p.Enabled != nil && !*p.Enabled
		}
	}
	var markets []map[string]any
	if err := a.list(path, &markets, "plugin", "marketplace", "list", "--json"); err != nil {
		return h, err
	}
	for _, m := range markets {
		if m["name"] == name.Product {
			h.marketplace, h.ours = true, a.names(m)
		}
	}
	return h, nil
}

func (a *Agents) list(path string, v any, args ...string) error {
	out, err := a.Run(path, args...)
	if err != nil {
		return err
	}
	// A tool may print a notice before the list.
	if i := bytes.IndexByte(out, '['); i >= 0 {
		out = out[i:]
	}
	if err := json.Unmarshal(bytes.TrimSpace(out), v); err != nil {
		return fmt.Errorf("%s: its answer is no list: %w", line(filepath.Base(path), args), err)
	}
	return nil
}

// names reports whether a value in v, however deep, is the agent folder.
func (a *Agents) names(v any) bool {
	switch v := v.(type) {
	case string:
		return samePath(strings.TrimPrefix(v, "Local: "), a.Dir()) // as Copilot CLI writes it
	case map[string]any:
		for _, x := range v {
			if a.names(x) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, a.names)
	}
	return false
}

// samePath compares two paths, links followed. The last part may not exist.
func samePath(x, y string) bool {
	real := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		if r, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
			return filepath.Join(r, filepath.Base(p))
		}
		return filepath.Clean(p)
	}
	if !filepath.IsAbs(x) {
		return false
	}
	x, y = real(x), real(y)
	return x == y || runtime.GOOS == "windows" && strings.EqualFold(x, y)
}

// Error is a tool that is not there or whose command failed, with what to
// run by hand.
type Error struct {
	Tool    Tool
	Message string
	ByHand  []string
}

func (e *Error) Error() string {
	return e.Message + "\nTo do it by hand, run:\n  " + strings.Join(e.ByHand, "\n  ")
}

func (a *Agents) program(t Tool, args [][]string) (string, error) {
	path, err := a.Find(t.ID)
	if err != nil {
		return "", &Error{Tool: t, Message: fmt.Sprintf("%s was not found: there is no `%s` on your PATH or in the usual folders.", t.Name, t.ID), ByHand: lines(t, args)}
	}
	return path, nil
}

// Connect writes the folder and has the tool use it. Doing it again is
// fine.
func (a *Agents) Connect(t Tool) error {
	return a.locked(func() error {
		if err := a.write(a.checks()); err != nil {
			return err
		}
		all := a.connectArgs(t)
		path, err := a.program(t, all)
		if err != nil {
			return err
		}
		// Copilot CLI refuses to add what it has. A tool that cannot say is
		// told everything.
		if h, err := a.held(path); err == nil && h.ours {
			all = all[1:]
		}
		for _, args := range all {
			if _, err := a.Run(path, args...); err != nil {
				return &Error{Tool: t, Message: line(t.ID, args) + " failed:\n" + err.Error(), ByHand: lines(t, all)}
			}
		}
		return a.remember(t.ID, true)
	})
}

// Disconnect takes the folder out of the tool, and removes it when no tool
// uses it any more.
func (a *Agents) Disconnect(t Tool) error {
	if !a.exists() && len(a.recorded()) == 0 {
		return nil // nothing was ever connected
	}
	return a.locked(func() error {
		all := t.disconnect
		path, err := a.program(t, all)
		if err != nil {
			if !slices.Contains(a.recorded(), t.ID) {
				return a.clean(t)
			}
			return err
		}
		h, err := a.held(path)
		if err != nil {
			return &Error{Tool: t, Message: err.Error(), ByHand: lines(t, all)}
		}
		if h.ours {
			for i, args := range all {
				if args[1] == "uninstall" && !h.plugin {
					continue
				}
				if _, err := a.Run(path, args...); err != nil {
					return &Error{Tool: t, Message: line(t.ID, args) + " failed:\n" + err.Error(), ByHand: lines(t, all[i:])}
				}
			}
		}
		return a.clean(t)
	})
}

// clean forgets the tool, and removes the folder unless another tool uses
// it or may do so.
func (a *Agents) clean(t Tool) error {
	if err := a.remember(t.ID, false); err != nil {
		return err
	}
	for _, o := range Tools {
		if o.ID == t.ID {
			continue
		}
		path, err := a.Find(o.ID)
		if err != nil {
			if slices.Contains(a.recorded(), o.ID) {
				return nil
			}
			continue
		}
		if h, err := a.held(path); err != nil || h.ours {
			return nil
		}
	}
	return os.RemoveAll(a.Dir())
}
