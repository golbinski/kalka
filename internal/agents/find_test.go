package agents

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestUsualDirs(t *testing.T) {
	home := t.TempDir()
	node := filepath.Join(home, ".nvm", "versions", "node", "v22.1.0", "bin")
	if err := os.MkdirAll(node, 0o755); err != nil {
		t.Fatal(err)
	}
	got := usualDirs("darwin", home, os.Getenv)
	for _, want := range []string{filepath.Join(home, ".local", "bin"), "/opt/homebrew/bin", "/usr/local/bin", node} {
		if !slices.Contains(got, want) {
			t.Errorf("%s is not looked in", want)
		}
	}
	env := map[string]string{"LOCALAPPDATA": "L", "APPDATA": "R"}
	if got := usualDirs("windows", home, func(k string) string { return env[k] }); !slices.Contains(got, filepath.Join("R", "npm")) {
		t.Errorf("windows: %v", got)
	}
}

// find looks beyond the PATH, and run gives a script the same folders.
func TestFindAndRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"kalka-test-tool":   "#!/bin/sh\n[ \"$1\" = fail ] && { echo 'it says no' >&2; exit 1; }\nkalka-test-helper \"$1\"\n",
		"kalka-test-helper": "#!/bin/sh\necho \"helped $1\"\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", "/usr/bin:/bin")
	path, err := find("kalka-test-tool")
	if err != nil || path != filepath.Join(bin, "kalka-test-tool") {
		t.Fatalf("%q %v", path, err)
	}
	if out, err := run(path, "me"); err != nil || strings.TrimSpace(string(out)) != "helped me" {
		t.Errorf("%q %v", out, err)
	}
	if _, err := run(path, "fail"); err == nil || err.Error() != "it says no" {
		t.Errorf("%v", err)
	}
	if _, err := find("kalka-test-nothing"); err == nil {
		t.Error("found nothing")
	}
}

func TestLine(t *testing.T) {
	if runtime.GOOS == "windows" {
		return
	}
	if got := line("claude", []string{"add", "/Users/ola's books/agents"}); got != `claude add '/Users/ola'\''s books/agents'` {
		t.Error(got)
	}
	if got := pathFix("darwin", "/Applications/Kalka.app/Contents/MacOS/kalka"); !strings.Contains(got, "ln -s /Applications/Kalka.app/Contents/MacOS/kalka ") {
		t.Error(got)
	}
}
