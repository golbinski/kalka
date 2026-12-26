// Package agentstest is Claude Code and Copilot CLI for tests: they answer
// the commands kalka runs and keep their settings in memory, so no test
// touches the developer's own.
package agentstest

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/golbinski/kalka/internal/agents"
)

// Tools are the fake tools.
type Tools struct {
	mu sync.Mutex
	// Here are the programs that are found.
	Here []string
	// Fail is the message a command ends with, by its start.
	Fail map[string]string
	// Market is the folder each tool has as the marketplace kalka, and
	// Installed whether it has the plugin.
	Market    map[string]string
	Installed map[string]bool
	// Ran is every command that ran.
	Ran []string
}

// New is the agents of a config folder with these programs installed.
func New(configDir, version string, here ...string) (*agents.Agents, *Tools) {
	f := &Tools{Here: here, Fail: map[string]string{}, Market: map[string]string{}, Installed: map[string]bool{}}
	return f.Agents(configDir, version), f
}

// Agents is another kalka on the same computer.
func (f *Tools) Agents(configDir, version string) *agents.Agents {
	return &agents.Agents{ConfigDir: configDir, Version: version, Find: f.find, Run: f.run}
}

func (f *Tools) find(program string) (string, error) {
	if !slices.Contains(f.Here, program) {
		return "", exec.ErrNotFound
	}
	return filepath.Join("bin", program), nil
}

func (f *Tools) run(path string, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	tool := filepath.Base(path)
	line := tool + " " + strings.Join(args, " ")
	f.Ran = append(f.Ran, line)
	for start, says := range f.Fail {
		if strings.HasPrefix(line, start) {
			return nil, errors.New(says)
		}
	}
	list := func(v []map[string]any) ([]byte, error) {
		if v == nil {
			v = []map[string]any{}
		}
		return json.Marshal(v)
	}
	market, ok := f.Market[tool]
	switch rest := strings.Join(args[1:], " "); {
	case rest == "list --json":
		var out []map[string]any
		if f.Installed[tool] && tool == "claude" {
			out = append(out, map[string]any{"id": "kalka@kalka", "enabled": true, "scope": "user"})
		} else if f.Installed[tool] {
			out = append(out, map[string]any{"name": "kalka", "marketplace": "kalka", "version": "1.0.0", "enabled": true, "source": "live", "installedFrom": market})
		} else if ok && tool == "copilot" {
			out = append(out, map[string]any{"name": "kalka", "marketplace": "kalka", "version": "1.0.0", "enabled": false, "source": "live", "installedFrom": market})
		}
		return list(out)
	case rest == "marketplace list --json":
		var out []map[string]any
		if ok && tool == "copilot" {
			out = append(out, map[string]any{"name": "kalka", "source": "Local: " + market, "isDefault": false})
		} else if ok {
			out = append(out, map[string]any{"name": "kalka", "source": map[string]any{"source": "directory", "path": market}})
		}
		return list(out)
	case strings.HasPrefix(rest, "marketplace add "):
		if ok && tool == "copilot" {
			return nil, errors.New(`Marketplace "kalka" already registered`)
		}
		f.Market[tool] = args[len(args)-1]
	case rest == "install kalka@kalka":
		if !ok {
			return nil, errors.New("no marketplace kalka")
		}
		f.Installed[tool] = true
	case rest == "uninstall kalka@kalka" && tool == "claude":
		if !f.Installed[tool] {
			return nil, errors.New("kalka is not installed")
		}
		f.Installed[tool] = false
	case rest == "marketplace remove kalka --force" && tool == "copilot":
		if !ok {
			return nil, errors.New(`Marketplace "kalka" is not registered`)
		}
		delete(f.Market, tool)
		f.Installed[tool] = false
	case rest == "marketplace remove kalka":
		if !ok || f.Installed[tool] {
			return nil, errors.New("no such marketplace, or a plugin of it is installed")
		}
		delete(f.Market, tool)
	default:
		return nil, errors.New("unknown command: " + line)
	}
	return nil, nil
}
