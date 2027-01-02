package cli

import (
	"bufio"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golbinski/kalka/samples"
)

// kalka samples needs no setup: it unpacks them and says how to read them
// (spec 12.1).
func TestSamplesBeforeSetup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KALKA_CONFIG_DIR", dir)
	want := "the samples are in " + samples.Folder(dir) + "\nto read them: kalka open \"" + samples.Folder(dir) + "\"\n"
	for range 2 {
		if code, out, errs := runCLI("samples"); code != 0 || out != want || errs != "" {
			t.Fatalf("%d %q %s", code, out, errs)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "samples", "library", "README.md")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI("samples", "extra"); code != exitUsage {
		t.Fatalf("usage: %d", code)
	}
}

// With kalka running they are a project folder of the app.
func TestSamplesOpenInTheApp(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a daemon in a subprocess")
	}
	w := newCLIWorld(t)
	if code, out, errs := w.kalka("samples"); code != 0 || !strings.Contains(out, "to read them: ") {
		t.Fatalf("not running: %d %s%s", code, out, errs)
	}
	if code, _, errs := w.kalka("team", "create", "depot"); code != 0 {
		t.Fatal(errs)
	}
	if code, out, errs := w.kalka("samples"); code != 0 || !strings.Contains(out, "they are open in kalka") {
		t.Fatalf("%d %s%s", code, out, errs)
	}
	b, err := os.ReadFile(filepath.Join(w.dir, "state.yaml"))
	if err != nil || !strings.Contains(string(b), filepath.Join("cfg", "samples")) {
		t.Fatalf("not among the project folders: %v\n%s", err, b)
	}
	if e, err := os.ReadDir(filepath.Join(w.folder, "personal")); err != nil || len(e) != 0 {
		t.Fatalf("something is in Personal: %v %v", e, err)
	}
}

// --open shows them without kalka running, as at the end of the Windows
// installer.
func TestSamplesOpen(t *testing.T) {
	for _, option := range []string{"--open", "--view"} {
		t.Run(option, func(t *testing.T) { samplesOpen(t, option) })
	}
}

func samplesOpen(t *testing.T, option string) {
	t.Setenv("KALKA_CONFIG_DIR", t.TempDir())
	cmd := kalkaCmd("samples", option, "--print")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	at, err := url.Parse(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequest(http.MethodGet, "http://"+at.Host+"/api/blueprints?team=project", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+at.Query().Get("token"))
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusOK || !strings.Contains(string(b), "sleep-when-idle.md") {
		t.Fatalf("%s %.200s", resp.Status, b)
	}
}
