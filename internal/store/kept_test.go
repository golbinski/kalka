package store

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

func parses(t *testing.T, want int64, f func()) {
	t.Helper()
	was := bp.Parsed.Load()
	f()
	if n := bp.Parsed.Load() - was; n != want {
		t.Errorf("%d texts parsed, want %d", n, want)
	}
}

func TestRead(t *testing.T) {
	s, dir := openStore(t)
	p := filepath.Join(dir, "a.md")
	put := func(text string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	title := func() string {
		f, err := s.Read(p)
		if err != nil {
			return err.Error()
		}
		return f.Doc.Title()
	}
	put("# One\n")
	at, _ := os.Stat(p)
	if title() != "One" {
		t.Error("not read")
	}
	parses(t, 0, func() { title() })
	// Of the same size and with the same time, as a tool may leave it.
	put("# Two\n")
	if err := os.Chtimes(p, at.ModTime(), at.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := title(); got != "Two" {
		t.Errorf("after an edit: %s", got)
	}
	if in, _ := s.Info(p); in.Title != "Two" {
		t.Errorf("the list says %s", in.Title)
	}
	// Load gives a document of one's own.
	f, err := s.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	f.Doc.SetFrontmatter("kalka_team", "desk")
	if shared, _ := s.Read(p); shared.Doc.Team() != "" {
		t.Error("a change of a loaded document reached the shared one")
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if got := title(); !strings.Contains(got, "a.md") || len(s.kept.docs) != 0 || s.kept.size != 0 {
		t.Errorf("a file that is gone: %q, %d kept, %d bytes", got, len(s.kept.docs), s.kept.size)
	}
}

func TestReadVersion(t *testing.T) {
	s, dir := openStore(t)
	if err := os.Mkdir(filepath.Join(dir, "desk"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, zip := range []bool{true, false} {
		s.SetSnapshotZip(zip)
		sn := s.SnapshotsAt(filepath.Join(dir, "desk"))
		put := func(v int64, title string) {
			t.Helper()
			if err := sn.Put("d1", v, []byte("# "+title+"\n")); err != nil {
				t.Fatal(err)
			}
		}
		title := func(v int64) string {
			d, ok := s.ReadVersion(filepath.Join(dir, "desk"), "d1", v)
			if !ok {
				return "none"
			}
			return d.Title()
		}
		put(1, "One")
		put(2, "Two")
		if a, b, c := title(1), title(2), title(3); a+b+c != "OneTwonone" {
			t.Errorf("zip %v: %s %s %s", zip, a, b, c)
		}
		parses(t, 0, func() { title(1); title(2) })
		put(2, "New")
		if got := title(2); got != "New" {
			t.Errorf("zip %v: a version replaced: %s", zip, got)
		}
		if err := sn.Remove("d1", 2); err != nil {
			t.Fatal(err)
		}
		if a, b := title(1), title(2); a+b != "Onenone" {
			t.Errorf("zip %v: a version removed: %s %s", zip, a, b)
		}
		if err := sn.Drop("d1"); err != nil {
			t.Fatal(err)
		}
		if got := title(1); got != "none" {
			t.Errorf("zip %v: all removed: %s", zip, got)
		}
	}
}

// What is kept does not grow without end.
func TestKeptIsBounded(t *testing.T) {
	old := keptMax
	keptMax = 1000
	t.Cleanup(func() { keptMax = old })
	var k kept
	text := "# A\n\n" + strings.Repeat("Lend the copy.\n", 5)
	for i := range 200 {
		if _, _, err := k.parse(strconv.Itoa(i), []byte(text)); err != nil {
			t.Fatal(err)
		}
		sum := 0
		for _, f := range k.docs {
			sum += len(f.Raw)
		}
		if k.size != sum || sum > keptMax {
			t.Fatalf("after %d: %d bytes, counted %d", i, sum, k.size)
		}
	}
	if len(k.docs) == 0 || len(k.docs) > keptMax/len(text) {
		t.Errorf("%d kept", len(k.docs))
	}
}

func TestReadAtOnce(t *testing.T) {
	s, dir := openStore(t)
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 50 {
				if i%10 == 0 {
					s.kept.drop(p)
				}
				if f, err := s.Read(p); err != nil || f.Doc.Title() != "One" {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}

func openStore(t *testing.T) (*Store, string) {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s, s.Dir()
}
