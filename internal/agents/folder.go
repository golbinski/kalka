// Package agents connects Claude Code and GitHub Copilot CLI to the agent
// guide this kalka carries (docs/agents.md). kalka writes a folder that
// both can read a plugin from, asks them with their own commands to use
// it, and rewrites it when a newer kalka starts.
package agents

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/lockfile"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/update"
	"github.com/golbinski/kalka/skills"
)

// DirName is the agent folder inside the config folder.
const DirName = "agents"

const (
	lockName   = "agents.lock"
	recordName = "agents.json"

	pluginDir   = "plugins/" + name.Product
	marketplace = ".claude-plugin/marketplace.json"
	// claudeManifest is written last: its version says that the folder is
	// whole, and it is the one file read when kalka starts.
	claudeManifest  = pluginDir + "/.claude-plugin/plugin.json"
	copilotManifest = pluginDir + "/.plugin/plugin.json"
	claudeHooks     = pluginDir + "/hooks/hooks.json"
	copilotHooks    = pluginDir + "/hooks/copilot.json"
)

// about describes the plugin in the lists of the tools.
const about = "Write, check and review kalka plans"

// hookTimeout is how many seconds a tool waits for a check.
const hookTimeout = 10

// Agents is what kalka does for agents on this computer.
type Agents struct {
	// ConfigDir is kalka's config folder, Version this kalka's version.
	ConfigDir, Version string
	// Find finds a program, and Run runs one; tests replace them.
	Find func(program string) (string, error)
	Run  func(path string, args ...string) (stdout []byte, err error)
}

// New is the agents of this computer.
func New(configDir, version string) *Agents {
	return &Agents{ConfigDir: configDir, Version: version, Find: find, Run: run}
}

// Dir is the agent folder.
func (a *Agents) Dir() string { return filepath.Join(a.ConfigDir, DirName) }

func (a *Agents) path(rel string) string { return filepath.Join(a.Dir(), filepath.FromSlash(rel)) }

// exists reports whether there is an agent folder.
func (a *Agents) exists() bool {
	st, err := os.Stat(a.Dir())
	return err == nil && st.IsDir()
}

// written is the version of the kalka that wrote the folder, "" when it is
// not there or not whole.
func (a *Agents) written() string {
	raw, err := os.ReadFile(a.path(claudeManifest))
	if err != nil {
		return ""
	}
	var m manifest
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	return m.Version
}

// checks reports whether files are checked after each edit. The hook files
// are the setting.
func (a *Agents) checks() bool {
	_, err := os.Stat(a.path(claudeHooks))
	return err == nil
}

// behind reports whether this kalka is a release newer than the one that
// wrote the folder, version v.
func (a *Agents) behind(v string) bool {
	own, err := update.Parse(a.Version)
	if err != nil {
		return false // a dev build
	}
	was, err := update.Parse(v)
	return err != nil || own.Compare(was) > 0
}

// Refresh rewrites the folder when this kalka is a newer release than the
// one that wrote it. It runs at the start of every command, and reads one
// small file.
func (a *Agents) Refresh() error {
	if v := a.written(); v == "" || !a.behind(v) {
		return nil
	}
	l, err := lockfile.Acquire(filepath.Join(a.ConfigDir, lockName))
	if errors.Is(err, lockfile.ErrHeld) {
		return nil // another kalka is writing it
	}
	if err != nil {
		return err
	}
	defer l.Release()
	if v := a.written(); v == "" || !a.behind(v) {
		return nil
	}
	return a.write(a.checks())
}

// locked runs f with no other kalka writing the folder.
func (a *Agents) locked(f func() error) error {
	if err := os.MkdirAll(a.ConfigDir, 0o700); err != nil {
		return err
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		l, err := lockfile.Acquire(filepath.Join(a.ConfigDir, lockName))
		if err == nil {
			defer l.Release()
			return f()
		}
		if !errors.Is(err, lockfile.ErrHeld) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("another kalka is writing %s; try again", a.Dir())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

type owner struct {
	Name string `json:"name"`
}

type manifest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      owner  `json:"author"`
	Hooks       string `json:"hooks,omitempty"`
}

type hook struct {
	Type       string `json:"type"`
	Command    string `json:"command"`
	If         string `json:"if,omitempty"`
	Timeout    int    `json:"timeout,omitempty"`
	TimeoutSec int    `json:"timeoutSec,omitempty"`
}

type claudeGroup struct {
	Matcher string `json:"matcher"`
	Hooks   []hook `json:"hooks"`
}

type copilotHook struct {
	Matcher string `json:"matcher"`
	hook
}

// HookCommand is what both tools run after an edit.
const HookCommand = name.Binary + " check --hook"

// files are the folder's files by their path in it, claudeManifest left
// out of the order: order lists it last.
func (a *Agents) files(checks bool) (order []string, files map[string][]byte, err error) {
	files = map[string][]byte{}
	put := func(path string, v any) {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if e := enc.Encode(v); e != nil {
			err = e
		}
		files[path] = b.Bytes()
	}
	put(marketplace, map[string]any{
		"name":        name.Product,
		"description": "The agent guide of the kalka installed on this computer",
		"owner":       owner{name.Product},
		"plugins":     []map[string]string{{"name": name.Product, "source": "./" + pluginDir, "description": about}},
	})
	m := manifest{Name: name.Product, Version: a.Version, Description: about, Author: owner{name.Product}}
	put(claudeManifest, m)
	if checks {
		m.Hooks = "hooks/copilot.json"
		put(claudeHooks, map[string]any{"hooks": map[string]any{"PostToolUse": []claudeGroup{{Matcher: "Edit|Write", Hooks: []hook{
			{Type: "command", Command: HookCommand, If: "Edit(*.md)", Timeout: hookTimeout},
			{Type: "command", Command: HookCommand, If: "Write(*.md)", Timeout: hookTimeout},
		}}}}})
		put(copilotHooks, map[string]any{"version": 1, "hooks": map[string]any{"postToolUse": []copilotHook{
			{Matcher: "create|edit|apply_patch", hook: hook{Type: "command", Command: HookCommand, TimeoutSec: hookTimeout}},
		}}})
	}
	put(copilotManifest, m)
	if e := fs.WalkDir(skills.Files, ".", func(p string, d fs.DirEntry, werr error) error {
		if werr != nil || d.IsDir() {
			return werr
		}
		b, rerr := skills.Files.ReadFile(p)
		files[pluginDir+"/skills/"+p] = b
		return rerr
	}); e != nil {
		err = e
	}
	for p := range files {
		if p != claudeManifest {
			order = append(order, p)
		}
	}
	slices.Sort(order)
	return append(order, claudeManifest), files, err
}

// write writes the folder: each file in one step, those that this version
// does not have removed, and the version last, so that a folder left half
// way is written again at the next start.
func (a *Agents) write(checks bool) error {
	order, files, err := a.files(checks)
	if err != nil {
		return err
	}
	for _, p := range order[:len(order)-1] {
		if err := a.put(p, files[p]); err != nil {
			return err
		}
	}
	if err := a.prune(files); err != nil {
		return err
	}
	return a.put(claudeManifest, files[claudeManifest])
}

func (a *Agents) put(rel string, data []byte) error {
	path := a.path(rel)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := fsutil.WriteAtomic(path, data, nil); err != nil {
		return err
	}
	return os.Chmod(path, 0o644)
}

// prune removes what is in the folder and not in files, and the folders
// left empty.
func (a *Agents) prune(files map[string][]byte) error {
	var dirs []string
	err := filepath.WalkDir(a.Dir(), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		rel, err := filepath.Rel(a.Dir(), p)
		if err != nil {
			return err
		}
		if _, keep := files[filepath.ToSlash(rel)]; keep {
			return nil
		}
		return os.Remove(p)
	})
	for _, d := range slices.Backward(dirs) {
		_ = os.Remove(d) // fails where the folder is not empty
	}
	return err
}

// SetChecks turns the check after each edit on or off.
func (a *Agents) SetChecks(on bool) error {
	if !a.exists() {
		return ErrNotConnected
	}
	return a.locked(func() error { return a.write(on) })
}

// ErrNotConnected: a setting of the agent folder, and no folder.
var ErrNotConnected = errors.New("connect Claude Code or Copilot CLI first")

// record is which tools kalka was asked to connect and not to disconnect.
// It keeps the folder for a tool that cannot be found, and says that a
// folder which is gone was there.
type record struct {
	Connected []string `json:"connected"`
}

func (a *Agents) recorded() []string {
	raw, err := os.ReadFile(filepath.Join(a.ConfigDir, recordName))
	var r record
	if err != nil || json.Unmarshal(raw, &r) != nil {
		return nil
	}
	return r.Connected
}

func (a *Agents) remember(id string, connected bool) error {
	ids := slices.DeleteFunc(a.recorded(), func(x string) bool { return x == id })
	if connected {
		ids = append(ids, id)
	}
	path := filepath.Join(a.ConfigDir, recordName)
	if len(ids) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	slices.Sort(ids)
	raw, err := json.Marshal(record{ids})
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, append(raw, '\n'), nil)
}
