package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/golbinski/kalka/internal/site"
)

// The script of docs/guide/ci.md, taken from its workflow and run against
// an archive made here, passes and fails as the page's table says.
func TestCIRecipe(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the recipe is for linux/amd64")
	}
	raw, err := os.ReadFile("../../docs/guide/ci.md")
	if err != nil {
		t.Fatal(err)
	}
	var flow struct {
		Jobs map[string]struct {
			Steps []struct{ Run string }
		}
	}
	script := ""
	for _, b := range site.Blocks(string(raw)) {
		if b.Lang == "yaml" {
			if err := yaml.Unmarshal([]byte(b.Body), &flow); err != nil {
				t.Fatal(err)
			}
			for _, s := range flow.Jobs["check"].Steps {
				script += s.Run
			}
		}
	}
	v := regexp.MustCompile(`(?m)^v=(\S+)$`).FindStringSubmatch(script)
	if v == nil || strings.Count(script, "url=https://github.com/golbinski/kalka/releases/download/v$v\n") != 1 {
		t.Fatalf("the script names no version or address:\n%s", script)
	}
	release := t.TempDir()
	script = strings.Replace(script, "https://github.com/golbinski/kalka/releases/download/v$v", "file://"+release, 1)
	base := "kalka_" + v[1] + "_linux_amd64"
	bin := filepath.Join(release, "kalka")
	if out, err := exec.Command("go", "build", "-o", bin, "github.com/golbinski/kalka/cmd/kalka").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	prog, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	var arch bytes.Buffer
	gz := gzip.NewWriter(&arch)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: base + "/kalka", Mode: 0o755, Size: int64(len(prog))}); err != nil {
		t.Fatal(err)
	}
	tw.Write(prog)
	tw.Close()
	gz.Close()
	putRelease := func(name string, body []byte) {
		if err := os.WriteFile(filepath.Join(release, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	putRelease(base+".tar.gz", arch.Bytes())
	sums := fmt.Sprintf("%x  %s.tar.gz\n%x  another_file.zip\n", sha256.Sum256(arch.Bytes()), base, sha256.Sum256(nil))
	putRelease("SHA256SUMS", []byte(sums))
	run := func(script, plan string) (int, string) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "docs/plans"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "docs/plans/plan.md"), []byte(plan), 0o644); err != nil {
			t.Fatal(err)
		}
		// As GitHub runs shell: bash.
		cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "KALKA_CONFIG_DIR="+t.TempDir())
		out, _ := cmd.CombinedOutput()
		return cmd.ProcessState.ExitCode(), string(out)
	}
	const fine = "# Holds\n\n```goals\ngoal G1: The next member learns that a copy waits\n```\n"
	const warning = fine + "\n```trace\nlane business\nstep B1: A copy is returned\n```\n"
	const wrong = "# Holds\n\n```goals\ngoal G1\n```\n"
	strict := strings.Replace(script, "check docs/plans || [ $? -eq 2 ]", "check docs/plans", 1)
	if strict == script {
		t.Fatal("the last line is not as the page explains it")
	}
	for _, c := range []struct {
		name, script, plan, says string
		fails                    bool
	}{
		{"fine", script, fine, "no problems", false},
		{"a warning", script, warning, "1 warning", false},
		{"an error", script, wrong, "1 error", true},
		{"a warning, stricter", strict, warning, "1 warning", true},
	} {
		if code, out := run(c.script, c.plan); (code != 0) != c.fails || !strings.Contains(out, c.says) {
			t.Errorf("%s: exit %d\n%s", c.name, code, out)
		}
	}
	// A file that is not the release's stops it.
	putRelease("SHA256SUMS", []byte(strings.Replace(sums, sums[:8], "00000000", 1)))
	if code, out := run(script, fine); code == 0 || strings.Contains(out, "checked:") {
		t.Errorf("a wrong checksum: exit %d\n%s", code, out)
	}
}
