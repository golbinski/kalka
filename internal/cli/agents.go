package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/golbinski/kalka/internal/agents"
	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/skills"
)

const agentsUsage = `usage: %[1]s agents [--json]
       %[1]s agents connect|disconnect <claude|copilot> [--json]
       %[1]s agents --check-after-edit on|off [--json]
       %[1]s agents guide [-o <file or dir>] [--force]
`

// agentsHere is the agents of this computer; tests replace it.
var agentsHere = agents.New

// RefreshAgents brings the agent folder up to this kalka's version. It
// runs whenever kalka starts, and a failure stops nothing: `kalka agents`
// and `kalka doctor` report a folder that is behind.
func RefreshAgents() {
	if dir, err := config.Dir(); err == nil {
		_ = agentsHere(dir, version).Refresh()
	}
}

// cmdAgents connects the tools agents run in (docs/agents.md).
func cmdAgents(args []string, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprintf(stderr, agentsUsage, name.Binary)
		return exitUsage
	}
	if len(args) > 0 && args[0] == "guide" {
		return cmdAgentsGuide(args[1:], stdout, stderr)
	}
	fs := flag.NewFlagSet("agents", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	checks := fs.String("check-after-edit", "", "on or off: check a kalka file after an agent edits it")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	dir, err := config.Dir()
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	a := agentsHere(dir, version)
	fail := func(err error) int { return failWith(*asJSON, stdout, stderr, fmt.Errorf("agents: %w", err)) }

	switch {
	case *checks != "":
		if len(pos) > 0 || (*checks != "on" && *checks != "off") {
			return usage()
		}
		if err := a.SetChecks(*checks == "on"); err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, a.State())
			return exitOK
		}
		fmt.Fprintf(stdout, "Check files after each edit: %s. Open sessions follow after a restart.\n", *checks)
		return exitOK
	case len(pos) == 0:
		s := a.State()
		if *asJSON {
			writeJSON(stdout, s)
		} else {
			printAgents(stdout, s)
		}
		return exitOK
	case len(pos) != 2 || pos[0] != "connect" && pos[0] != "disconnect":
		return usage()
	}
	t, ok := agents.ToolByID(pos[1])
	if !ok {
		fmt.Fprintf(stderr, "agents: kalka connects claude and copilot, not %q\n", pos[1])
		return exitUsage
	}
	if pos[0] == "disconnect" {
		if err := a.Disconnect(t); err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, a.State())
			return exitOK
		}
		fmt.Fprintf(stdout, "%s is not connected any more. Open sessions follow after a restart.\n", t.Name)
		return exitOK
	}
	if err := a.Connect(t); err != nil {
		return fail(err)
	}
	s := a.State()
	if *asJSON {
		writeJSON(stdout, s)
		return exitOK
	}
	fmt.Fprintf(stdout, "%s is connected. Open sessions see the agent guide after a restart.\n", t.Name)
	if s.Problem != "" {
		fmt.Fprintf(stdout, "\nBut %s: %s.\n", s.Problem, s.Fix)
	}
	return exitOK
}

func printAgents(w io.Writer, s agents.State) {
	words := map[string]string{agents.NotFound: "not found", agents.NotConnected: "not connected", agents.Connected: "connected", agents.Unknown: "did not answer"}
	for _, t := range s.Tools {
		fmt.Fprintf(w, "%-12s %s", t.Name, words[t.State])
		if t.Problem != "" {
			fmt.Fprintf(w, ": %s", t.Problem)
		} else if t.State == agents.NotConnected {
			fmt.Fprintf(w, " (%s agents connect %s)", name.Binary, t.ID)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
	if s.Written == "" {
		fmt.Fprintf(w, "Folder: none; connecting writes %s\n", s.Folder)
	} else {
		fmt.Fprintf(w, "Folder: %s, version %s\n", s.Folder, s.Written)
	}
	on := "off"
	if s.Checks {
		on = "on"
	}
	fmt.Fprintf(w, "Check files after each edit: %s\n", on)
	if s.Problem != "" {
		fmt.Fprintf(w, "\nWarning: %s. To fix it, %s.\n", s.Problem, s.Fix)
	}
}

// cmdAgentsGuide prints the agent guide, or writes it to a file.
func cmdAgentsGuide(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("agents guide", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("o", "", "write to this file, or into this directory as "+skills.FileName+" (default: stdout)")
	force := fs.Bool("force", false, "overwrite an existing file")
	asJSON := fs.Bool("json", false, "machine-readable output")
	if pos, err := parseInterspersed(fs, args); err != nil || len(pos) > 0 {
		fmt.Fprintf(stderr, agentsUsage, name.Binary)
		return exitUsage
	}
	if *out == "" || *out == "-" {
		if _, err := stdout.Write(skills.Guide()); err != nil {
			return failWith(*asJSON, stdout, stderr, err)
		}
		return exitOK
	}
	path := *out
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		path = filepath.Join(path, skills.FileName)
	}
	if _, err := os.Stat(path); err == nil && !*force {
		fmt.Fprintf(stderr, "%s already exists; add --force to overwrite it\n", path)
		return exitProblems
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if err := fsutil.WriteAtomic(path, skills.Guide(), nil); err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	_ = os.Chmod(path, 0o644)
	if *asJSON {
		writeJSON(stdout, map[string]string{"path": path})
	} else {
		fmt.Fprintf(stdout, "wrote %s\n", path)
	}
	return exitOK
}
