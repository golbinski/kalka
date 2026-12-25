package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golbinski/kalka/internal/agents/agentstest"
	"github.com/golbinski/kalka/skills"
)

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, nil, &out, &errb, time.Now)
	return code, out.String(), errb.String()
}

// `kalka agents guide` (spec 6.13).
func TestAgentsGuide(t *testing.T) {
	// To stdout: exactly the embedded bytes.
	code, out, _ := runCLI("agents", "guide")
	if code != exitOK || out != string(skills.Guide()) {
		t.Fatalf("stdout export: %d, %d bytes", code, len(out))
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "SKILL.md")
	if code, _, errs := runCLI("agents", "guide", "-o", file); code != exitOK {
		t.Fatalf("-o: %d %s", code, errs)
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, skills.Guide()) {
		t.Fatal("-o wrote different bytes")
	}

	// No overwrite without --force; the file is left alone.
	os.WriteFile(file, []byte("my own notes\n"), 0o644)
	code, _, errs := runCLI("agents", "guide", "-o", file)
	if b, _ := os.ReadFile(file); code != exitProblems || !strings.Contains(errs, "--force") || string(b) != "my own notes\n" {
		t.Fatalf("overwrite refused: %d %q %q", code, errs, b)
	}
	if code, _, _ := runCLI("agents", "guide", "-o", file, "--force"); code != exitOK {
		t.Fatal("--force")
	}
	if b, _ := os.ReadFile(file); !bytes.Equal(b, skills.Guide()) {
		t.Fatal("--force did not overwrite")
	}

	dir = t.TempDir()
	// A directory gets the guide's own file name.
	if code, out, _ := runCLI("agents", "guide", "-o", dir, "--json"); code != exitOK || !strings.Contains(out, skills.FileName) {
		t.Fatalf("dir: %d %s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, skills.FileName)); !bytes.Equal(b, skills.Guide()) {
		t.Fatal("dir export")
	}

	if code, _, _ := runCLI("agents", "bogus"); code != exitUsage {
		t.Fatal("bogus subcommand")
	}
}

// kalka agents with tools that are not the developer's (docs/agents.md).
func TestAgentsCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KALKA_CONFIG_DIR", dir)
	oldHere, oldVersion := agentsHere, version
	defer func() { agentsHere, version = oldHere, oldVersion }()
	_, tools := agentstest.New(dir, "", "claude", "kalka")
	agentsHere = tools.Agents
	version = "1.0.0"

	expect := func(code int, want string, args ...string) {
		t.Helper()
		got, out, errs := runCLI(args...)
		if got != code || !strings.Contains(out+errs, want) {
			t.Errorf("%v: exit %d\n%s%s", args, got, out, errs)
		}
	}
	expect(exitOK, "Claude Code  not connected (kalka agents connect claude)\nCopilot CLI  not found\n", "agents")
	expect(exitProblems, "connect Claude Code or Copilot CLI first", "agents", "--check-after-edit", "on")
	expect(exitProblems, "copilot plugin install kalka@kalka", "agents", "connect", "copilot")
	expect(exitOK, "Claude Code is connected.", "agents", "connect", "claude")
	expect(exitOK, "Check files after each edit: on.", "agents", "--check-after-edit", "on")
	expect(exitOK, "version 1.0.0\nCheck files after each edit: on\n", "agents")

	// Any command of a newer kalka rewrites the folder, and keeps the choice.
	version = "1.1.0"
	expect(exitOK, "kalka 1.1.0", "version")
	expect(exitOK, `"folder_version": "1.1.0"`, "agents", "--json")
	expect(exitOK, `"check_after_edit": true`, "agents", "--json")
	version = "1.0.5"
	expect(exitOK, "version 1.1.0", "agents")

	expect(exitOK, "not connected any more", "agents", "disconnect", "claude")
	expect(exitOK, "Folder: none", "agents")
	for _, args := range [][]string{{"agents", "connect"}, {"agents", "connect", "cursor"}, {"agents", "--check-after-edit", "maybe"}, {"agents", "bogus"}} {
		expect(exitUsage, "", args...)
	}
}
