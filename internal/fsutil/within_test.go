package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

// A link belongs to a folder by where it is and by where it leads.
func TestWithin(t *testing.T) {
	root := t.TempDir()
	in, out := filepath.Join(root, "in"), filepath.Join(root, "out")
	for _, d := range []string{filepath.Join(in, "a"), out} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{filepath.Join(in, "a", "x.md"), filepath.Join(out, "y.md")} {
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		filepath.Join(out, "to-x.md"):     filepath.Join(in, "a", "x.md"),
		filepath.Join(in, "a", "to-y.md"): filepath.Join(out, "y.md"),
		filepath.Join(root, "in2"):        in,
	}
	for at, to := range links {
		if err := os.Symlink(to, at); err != nil {
			t.Skip("no links here:", err)
		}
	}
	x := filepath.Join("a", "x.md")
	for path, want := range map[string]string{
		filepath.Join(in, "a", "x.md"):          x,
		filepath.Join(root, "in2", "a", "x.md"): x,
		filepath.Join(out, "to-x.md"):           x,
		filepath.Join(in, "a", "to-y.md"):       filepath.Join("a", "to-y.md"),
		filepath.Join(out, "y.md"):              "",
		filepath.Join(root, "in-other", "x.md"): "",
	} {
		rel, ok := Within(in, path)
		if ok != (want != "") || ok && rel != want {
			t.Errorf("%s: %q %v, want %q", path, rel, ok, want)
		}
	}
}
