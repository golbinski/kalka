package identity

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The key is made once. A lost one comes back from its copy, and without
// a copy nothing makes another.
func TestKeyIsMadeOnce(t *testing.T) {
	dir, kept := t.TempDir(), filepath.Join(t.TempDir(), "copies")
	path := filepath.Join(dir, KeyFile)
	if _, _, err := Load(dir, kept); !errors.Is(err, ErrGone) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("reading made a key")
	}
	k1, err := Create(dir, kept)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dir, kept); err == nil {
		t.Fatal("a key was replaced")
	}
	os.Remove(path)
	k2, restored, err := Load(dir, kept)
	if err != nil || !restored || !k1.Equal(k2) {
		t.Fatalf("not put back: %v %v", restored, err)
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{path, filepath.Join(kept, KeyFile)} {
			if info, err := os.Stat(p); err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("%s: %v", p, err)
			}
		}
	}

	backup, _ := os.ReadFile(path)
	os.Remove(path)
	os.Remove(filepath.Join(kept, KeyFile))
	if _, err := Take(dir, kept, []byte("not a key")); err == nil {
		t.Fatal("took what is not a key")
	}
	k3, err := Take(dir, kept, backup)
	if err != nil || !k1.Equal(k3) {
		t.Fatal(err)
	}
	// The copy follows a key somebody put there by hand.
	os.Remove(filepath.Join(kept, KeyFile))
	if _, restored, err := Load(dir, kept); err != nil || restored {
		t.Fatal(err)
	}
	if _, err := LoadKey(kept); err != nil {
		t.Fatal(err)
	}
}
