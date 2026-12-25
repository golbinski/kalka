package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
