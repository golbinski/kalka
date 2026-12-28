package samples

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// list is what a folder holds: its files, with their text.
func list(t *testing.T, f fs.FS) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := fs.WalkDir(f, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(f, p)
		out[p] = string(b)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// kalka holds what the repository's samples folder has, a README beside the
// plans of each, and the version of a domain that a sample still reads.
func TestAllAreBuiltIn(t *testing.T) {
	in, here := list(t, files), list(t, os.DirFS("."))
	maps.DeleteFunc(here, func(p, _ string) bool { return !strings.Contains(p, "/") }) // samples.go, README.md
	if !maps.Equal(in, here) {
		t.Fatalf("%d built in, %d in the folder", len(in), len(here))
	}
	for _, p := range []string{"seastar/README.md", "lending/loans-domain.md", "lending/.kalka/snapshots/3f9c2a71-5d0e-4b8a-9e16-c47d20b58a93/v1.md"} {
		if in[p] == "" {
			t.Errorf("no %s", p)
		}
	}
}

func TestUnpack(t *testing.T) {
	cfg := t.TempDir()
	if err := Refresh(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Folder(cfg)); !os.IsNotExist(err) {
		t.Fatalf("a folder nobody asked for: %v", err)
	}
	dir, err := Unpack(cfg)
	if err != nil || dir != filepath.Join(cfg, "samples") {
		t.Fatalf("%s %v", dir, err)
	}
	want := list(t, files)
	if got := list(t, os.DirFS(dir)); !maps.Equal(got, want) {
		t.Fatalf("%d files, want %d", len(got), len(want))
	}
	kept, err := os.Stat(filepath.Join(dir, "seastar", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	// As another version left it: a sample that is gone, one that changed,
	// one that is missing, a folder where a file is now.
	for _, p := range []string{"old/plan.md", "seastar/dropped.md", "lending/loans-domain.md", "beads/README.md/x.md"} {
		p = filepath.Join(dir, filepath.FromSlash(p))
		if strings.HasSuffix(p, "x.md") {
			_ = os.Remove(filepath.Dir(p))
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(filepath.Join(dir, "conan")); err != nil {
		t.Fatal(err)
	}
	if err := Refresh(cfg); err != nil {
		t.Fatal(err)
	}
	if got := list(t, os.DirFS(dir)); !maps.Equal(got, want) {
		t.Fatalf("again: %d files, want %d", len(got), len(want))
	}
	if _, err := os.Stat(filepath.Join(dir, "old")); !os.IsNotExist(err) {
		t.Fatalf("an old folder stayed: %v", err)
	}
	if now, err := os.Stat(filepath.Join(dir, "seastar", "README.md")); err != nil || !now.ModTime().Equal(kept.ModTime()) {
		t.Fatalf("a file that was right was written again: %v", err)
	}
	if _, err := Unpack(""); err == nil {
		t.Fatal("no folder")
	}
}
