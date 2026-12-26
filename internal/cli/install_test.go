package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/site"
)

// The scripts of docs/install.md find the latest release, download it and
// put it in its place, here from a server that answers as GitHub does.
func TestInstallScripts(t *testing.T) {
	const base = "kalka_9.8.7_"
	var tgz, zipped bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: base + "linux_amd64/kalka", Mode: 0o755, Size: 5}); err != nil {
		t.Fatal(err)
	}
	tw.Write([]byte("kalka"))
	tw.Close()
	gz.Close()
	zw := zip.NewWriter(&zipped)
	w, err := zw.Create(base + "windows_amd64/kalka.exe")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("kalka"))
	zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(w, r, "/releases/tag/v9.8.7", http.StatusFound)
		case "/releases/tag/v9.8.7":
		case "/releases/download/v9.8.7/" + base + "linux_amd64.tar.gz":
			w.Write(tgz.Bytes())
		case "/releases/download/v9.8.7/" + base + "windows_amd64.zip":
			w.Write(zipped.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	raw, err := os.ReadFile("../../docs/install.md")
	if err != nil {
		t.Fatal(err)
	}
	lang := "sh"
	if runtime.GOOS == "windows" {
		lang = "powershell"
	}
	script := ""
	for _, b := range site.Blocks(strings.ReplaceAll(string(raw), "\r\n", "\n")) {
		if b.Lang == lang && strings.Contains(b.Body, "/releases/latest") {
			script = strings.ReplaceAll(b.Body, site.Repo, srv.URL)
			break
		}
	}
	if script == "" {
		t.Fatalf("no %s script finds the latest release", lang)
	}
	home := t.TempDir()
	cmd := exec.Command("sh", "-ec", script)
	put := filepath.Join(home, ".local", "bin", "kalka")
	if runtime.GOOS == "windows" {
		// The last line puts it on this user's real PATH.
		script, _, _ = strings.Cut(script, "\n& ")
		cmd = exec.Command("powershell", "-NoProfile", "-Command", "$ErrorActionPreference = 'Stop'\n"+script)
		put = filepath.Join(home, "Programs", base+"windows_amd64", "kalka.exe")
	}
	// Started from PowerShell 7, Windows PowerShell would take over its
	// modules, which it cannot run. A terminal of its own has not got them.
	env := slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(strings.ToLower(v), "psmodulepath=") })
	cmd.Dir, cmd.Env = t.TempDir(), append(env, "HOME="+home, "LOCALAPPDATA="+home)
	out, err := cmd.CombinedOutput()
	if got, _ := os.ReadFile(put); err != nil || string(got) != "kalka" {
		t.Errorf("%v: %s is %q\n%s", err, put, got, out)
	}
}
