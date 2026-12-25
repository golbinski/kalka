package agents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// runTimeout bounds one command of a tool.
const runTimeout = time.Minute

// usualDirs are the folders the tools and kalka are usually installed in.
// An app started from the desktop often has a shorter PATH than a terminal.
func usualDirs(goos, home string, env func(string) string) []string {
	if goos == "windows" {
		local, roaming := env("LOCALAPPDATA"), env("APPDATA")
		return []string{
			filepath.Join(home, ".local", "bin"),
			filepath.Join(roaming, "npm"),
			filepath.Join(local, "Microsoft", "WinGet", "Links"),
			filepath.Join(local, "Programs", "kalka"),
			filepath.Join(local, "Volta", "bin"),
			filepath.Join(home, "scoop", "shims"),
		}
	}
	dirs := []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, "bin"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/home/linuxbrew/.linuxbrew/bin",
		filepath.Join(home, ".npm-global", "bin"),
		filepath.Join(home, ".volta", "bin"),
		filepath.Join(home, ".bun", "bin"),
	}
	node, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin"))
	slices.Reverse(node) // the newest first, more or less
	return append(dirs, node...)
}

func searchDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := filepath.SplitList(os.Getenv("PATH"))
	for _, d := range usualDirs(runtime.GOOS, home, os.Getenv) {
		if filepath.IsAbs(d) && !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// find is a program on the PATH or in one of the usual folders.
func find(program string) (string, error) {
	if p, err := exec.LookPath(program); err == nil {
		return p, nil
	}
	for _, d := range searchDirs() {
		if !filepath.IsAbs(d) {
			continue
		}
		if p, err := exec.LookPath(filepath.Join(d, program)); err == nil {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

// run runs a tool's command. The error of one that fails is what the tool
// printed.
func run(path string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	hideWindow(cmd)
	cmd.WaitDelay = 2 * time.Second
	// A tool that is a script finds what runs it beside itself.
	cmd.Env = append(os.Environ(), "PATH="+strings.Join(searchDirs(), string(filepath.ListSeparator)))
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	switch {
	case err == nil:
		return out.Bytes(), nil
	case ctx.Err() != nil:
		return nil, fmt.Errorf("no answer in %s", runTimeout)
	}
	if said := strings.TrimSpace(out.String() + "\n" + errb.String()); said != "" {
		return nil, errors.New(said)
	}
	return nil, err
}
