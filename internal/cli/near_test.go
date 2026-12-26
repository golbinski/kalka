package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	nearDomain = "---\nkalka_kind: domain\nkalka_domain: library\n---\n\n# Library\n\n```invariants\ninvariant L1: A copy is on one loan at a time\n```\n"
	nearPlan   = "---\nkalka_parent: library\n---\n\n# Lend\n\n```trace\nlane code\nstep C1: Lend the copy\n  guards library#%s\n```\n"
)

// nearFiles writes files below a new folder and returns it.
func nearFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A file named alone finds the domain in its own folder, in those below, and
// in a repository in those above.
func TestCheckFindsTheDomainNearTheFile(t *testing.T) {
	bad := fmt.Sprintf(nearPlan, "L9")
	other := strings.Replace(nearDomain, "invariant L1", "invariant L9", 1)
	for name, c := range map[string]struct {
		files map[string]string
		found bool
	}{
		"beside":        {map[string]string{"plans/lend.md": bad, "plans/library.md": nearDomain}, true},
		"below":         {map[string]string{"plans/lend.md": bad, "plans/domains/library.md": nearDomain}, true},
		"above":         {map[string]string{".git/HEAD": "", "docs/library.md": nearDomain, "docs/plans/a/lend.md": bad}, true},
		"no repository": {map[string]string{"library.md": nearDomain, "plans/lend.md": bad}, false},
		"outside it":    {map[string]string{"library.md": nearDomain, "plans/.git": "gitdir: x", "plans/lend.md": bad}, false},
		// The nearest counts: library#L9 is only in the one further away.
		"two": {map[string]string{".git/HEAD": "", "a/library.md": other, "plans/lend.md": bad, "plans/z.md": nearDomain}, true},
	} {
		t.Run(name, func(t *testing.T) {
			file := "plans/lend.md"
			if name == "above" {
				file = "docs/plans/a/lend.md"
			}
			path := filepath.Join(nearFiles(t, c.files), filepath.FromSlash(file))
			_, out, errs := runCLI("check", path)
			if got := strings.Contains(out, "unknown-invariant"); got != c.found {
				t.Errorf("%s", out)
			}
			if strings.Contains(out, "domain-not-here") == c.found {
				t.Errorf("%s", out)
			}
			if !strings.Contains(errs, "1 file checked") {
				t.Errorf("only the named file is checked: %s", errs)
			}
			// The hook tells the same, and does not go up.
			in, err := json.Marshal(map[string]any{"tool_input": map[string]any{"file_path": path}})
			if err != nil {
				t.Fatal(err)
			}
			if got := runHook(t, string(in)); strings.Contains(got, "unknown-invariant") != (c.found && name != "above") {
				t.Errorf("hook: %s", got)
			}
			_, out, _ = runCLI("context", path)
			if strings.Contains(out, "A copy is on one loan") != c.found {
				t.Errorf("context: %s", out)
			}
		})
	}
}

// Who guards a domain's invariant is known without --domain.
func TestInvariantsReadsThePlansNearTheFile(t *testing.T) {
	dir := nearFiles(t, map[string]string{"library.md": nearDomain, "plans/lend.md": fmt.Sprintf(nearPlan, "L1")})
	_, out, _ := runCLI("invariants", filepath.Join(dir, "library.md"))
	if !strings.Contains(out, "lend.md") || !strings.Contains(out, "C1  Lend the copy") {
		t.Error(out)
	}
	if err := os.Remove(filepath.Join(dir, "plans", "lend.md")); err != nil {
		t.Fatal(err)
	}
	if _, out, _ = runCLI("invariants", filepath.Join(dir, "library.md")); !strings.Contains(out, "plans elsewhere were not read") {
		t.Error(out)
	}
}

// A file in the local folder is read with that folder, as ever.
func TestCheckInTheLocalFolder(t *testing.T) {
	dir := nearFiles(t, map[string]string{"blueprints/library.md": nearDomain, "blueprints/lib/lend.md": fmt.Sprintf(nearPlan, "L9"), "elsewhere/lend.md": fmt.Sprintf(nearPlan, "L9")})
	if err := os.WriteFile(filepath.Join(os.Getenv("KALKA_CONFIG_DIR"), "config.yaml"), []byte("folder: "+filepath.Join(dir, "blueprints")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"blueprints/lib/lend.md", "elsewhere/lend.md"} {
		if _, out, _ := runCLI("check", filepath.Join(dir, p)); !strings.Contains(out, "unknown-invariant") {
			t.Errorf("%s: %s", p, out)
		}
	}
}
