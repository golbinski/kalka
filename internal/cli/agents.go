package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/skills"
)

const agentsUsage = "usage: %[1]s agents guide [-o <file or dir>] [--force]\n"

// cmdAgents is what kalka does for agents (spec 6.13).
func cmdAgents(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "guide" {
		return cmdAgentsGuide(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, agentsUsage, name.Binary)
	return exitUsage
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
