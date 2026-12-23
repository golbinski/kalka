package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAside(t *testing.T) {
	a := AsideAt(t.TempDir())
	const id = "6f1c2b9e-4d7a-4c3e-9b1a-2e5f8c7d6a41"
	one, two := []byte("# Lockers\n\nOne.\n"), []byte("# Lockers\n\nTwo.\n")
	for _, raw := range [][]byte{one, two, one} {
		if err := a.Put(id, raw); err != nil {
			t.Fatal(err)
		}
	}
	if raw, ok := a.Get(id, PlanHashOf(two)); !ok || string(raw) != string(two) {
		t.Fatalf("got %q %v", raw, ok)
	}
	// A file changed on disk is not the text it is named after.
	if err := os.WriteFile(filepath.Join(a.Dir, id, PlanHashOf(two)+".md"), one, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.Get(id, PlanHashOf(two)); ok {
		t.Fatal("a changed file was read")
	}
	if err := a.Remove(id, PlanHashOf(one)); err != nil || !a.Has(id) {
		t.Fatalf("after one removal: %v, has %v", err, a.Has(id))
	}
	if err := a.Remove(id, PlanHashOf(two)); err != nil || a.Has(id) {
		t.Fatalf("after both removals: %v, has %v", err, a.Has(id))
	}
	if err := a.Put("../out", one); err == nil {
		t.Fatal("a bad id was accepted")
	}
}
