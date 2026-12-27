package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golbinski/kalka/internal/core"
)

// The ways back a person has at the command line, and the questions before
// what cannot be taken back (spec 12, 14.2, 20.6).
func TestTrashCommands(t *testing.T) {
	if testing.Short() {
		t.Skip("starts daemons in subprocesses")
	}
	w := newCLIWorld(t)
	ok := func(args ...string) string {
		t.Helper()
		code, out, errs := w.kalka(args...)
		if code != 0 {
			t.Fatalf("kalka %s: %d %s %s", strings.Join(args, " "), code, out, errs)
		}
		return out
	}
	refused := func(kind string, args ...string) {
		t.Helper()
		if code, out, _ := w.kalka(append(args, "--json")...); code == 0 || !strings.Contains(out, `"kind": "`+kind+`"`) {
			t.Fatalf("kalka %s: %d %s", strings.Join(args, " "), code, out)
		}
	}
	list := func(want int) []core.TrashItem {
		t.Helper()
		var v struct{ Trash []core.TrashItem }
		for end := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
			v.Trash = nil
			if err := json.Unmarshal([]byte(ok("trash", "--json")), &v); err != nil {
				t.Fatal(err)
			}
			if len(v.Trash) == want {
				return v.Trash
			}
			if time.Now().After(end) {
				t.Fatalf("trash: %+v, want %d", v.Trash, want)
			}
		}
	}

	ok("team", "create", "lib")
	draft := filepath.Join(w.folder, "personal", "holds.md")
	if err := os.WriteFile(draft, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	ok("publish", draft)
	file := filepath.Join(w.folder, "lib", "holds.md")

	// Deleting for the team is asked, and comes back as a new document.
	refused("needs-yes", "delete", file)
	if code, _, errs := w.kalka("delete", file); code == 0 || !strings.Contains(errs, "for every member of lib?") {
		t.Fatalf("delete without a terminal: %d %s", code, errs)
	}
	if out := ok("delete", file, "--yes"); !strings.Contains(out, "kalka trash restore") {
		t.Fatal(out)
	}
	it := list(1)[0]
	if out := ok("trash"); !strings.Contains(out, it.ID) || !strings.Contains(out, "deleted for the team by alice@corp.com") {
		t.Fatal(out)
	}
	if out := ok("trash", "show", it.ID); !strings.Contains(out, "## Plan") {
		t.Fatal(out)
	}
	if out := ok("trash", "restore", it.ID); !strings.Contains(out, "it is a new document") {
		t.Fatal(out)
	}

	// A folder of a team that is gone.
	time.Sleep(core.CopySettle + time.Second)
	if err := os.RemoveAll(filepath.Join(w.folder, "lib")); err != nil {
		t.Fatal(err)
	}
	it = list(1)[0]
	if out := ok("teams"); it.What != core.TrashTeamFolder || !strings.Contains(out, "its folder is gone") {
		t.Fatalf("%+v %s", it, out)
	}
	refused("needs-yes", "trash", "delete", it.ID)
	ok("trash", "restore", it.ID)
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}

	// An earlier copy, and the setting.
	raw, _ := os.ReadFile(file)
	time.Sleep(core.CopySettle + time.Second)
	if err := os.WriteFile(file, []byte(strings.Replace(string(raw), "## Plan", "## Plan\n\nMore.", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	var c core.EarlierCopies
	for end := time.Now().Add(15 * time.Second); len(c.Copies) == 0; time.Sleep(100 * time.Millisecond) {
		if err := json.Unmarshal([]byte(ok("trash", "copies", file, "--json")), &c); err != nil || time.Now().After(end) {
			log, _ := os.ReadFile(filepath.Join(w.dir, "kalka.log"))
			t.Fatalf("no earlier copy: %v\n%s", err, log)
		}
	}
	ok("trash", "copies", file, "--restore", c.Copies[0].Date)
	if now, _ := os.ReadFile(file); strings.Contains(string(now), "More.") {
		t.Fatalf("not restored: %s", now)
	}
	if out := ok("settings", "--keep-copies", "90"); !strings.Contains(out, "90 days") {
		t.Fatal(out)
	}
	// The blueprint folder is gone: no list says that there is nothing.
	ok("stop")
	away := w.folder + "-elsewhere"
	if err := os.Rename(w.folder, away); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]string{{"teams"}, {"waiting"}, {"waiting", "--team", "lib"}, {"status"}} {
		if out := ok(c...); !strings.Contains(out, "is not there, and nothing is written") || !strings.Contains(out, "trash restore folder") {
			t.Errorf("kalka %s: %s", strings.Join(c, " "), out)
		}
	}
	if out := ok("teams", "--json"); !strings.Contains(out, `"folder_away": true`) {
		t.Error(out)
	}
	fix := func() string { _, out, _ := w.kalka("doctor"); return out }
	if out := fix(); !strings.Contains(out, "kalka trash restore folder") {
		t.Error(out)
	}
	// An empty folder in its place is not the folder.
	if err := os.Mkdir(w.folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if out := fix(); !strings.Contains(out, "kalka trash restore folder") {
		t.Error(out)
	}
	if err := os.Remove(w.folder); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(away, w.folder); err != nil {
		t.Fatal(err)
	}

	refused("needs-yes", "settings", "--keep-copies", "off")
	if out := ok("settings", "--keep-copies", "off", "--yes"); !strings.Contains(out, "keep copies    off") {
		t.Fatal(out)
	}
	if code, _, _ := w.kalka("settings", "--keep-copies", "soon"); code != exitUsage {
		t.Fatalf("soon: %d", code)
	}
}

// A computer that is set up never gets another key by itself (spec 8.1).
func TestKeyGone(t *testing.T) {
	if testing.Short() {
		t.Skip("starts daemons in subprocesses")
	}
	w := newCLIWorld(t)
	key := filepath.Join(w.dir, "identity.key")
	kept := filepath.Join(w.dir, "copies", "identity.key")
	if code, _, errs := w.kalka("team", "create", "lib"); code != 0 {
		t.Fatal(errs)
	}
	stop := func() {
		t.Helper()
		if code, _, errs := w.kalka("stop"); code != 0 {
			t.Fatal(errs)
		}
	}
	stop()
	backup, err := os.ReadFile(key)
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(key)
	if code, out, errs := w.kalka("teams"); code != 0 || !strings.Contains(out, "owner") {
		t.Fatalf("not put back from the copy: %d %s %s", code, out, errs)
	}

	os.Remove(key)
	os.Remove(kept)
	plan := filepath.Join(w.folder, "personal", "plan.md")
	if err := os.WriteFile(plan, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"comment", plan, "--anchor", "plan", "-m", "First."}, {"teams"}, {"team", "create", "two"}} {
		if code, _, errs := w.kalka(args...); code == 0 || !strings.Contains(errs, "setup --key") {
			t.Fatalf("kalka %v: %d %s", args, code, errs)
		}
	}
	if code, out, _ := w.kalka("doctor"); code == 0 || !strings.Contains(out, "key is gone") {
		t.Fatal(out)
	}
	if _, err := os.Stat(key); err == nil {
		t.Fatal("a command made a key")
	}
	if code, out, _ := w.kalka("setup", "--new-key"); code != 0 || !strings.Contains(out, "lib does not know this key, and you are its only owner") {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := w.kalka("doctor"); code == 0 || !strings.Contains(out, "another key than this computer's has your email in lib") {
		t.Fatal(out)
	}

	os.Remove(key)
	os.Remove(kept)
	b := filepath.Join(t.TempDir(), "backup.key")
	if err := os.WriteFile(b, backup, 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := w.kalka("setup", "--key", b); code != 0 || strings.Contains(out, "does not know") {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	if code, out, _ := w.kalka("teams"); code != 0 || !strings.Contains(out, "owner") {
		t.Fatal(out)
	}
	if code, _, _ := w.kalka("setup", "--new-key"); code == 0 {
		t.Fatal("a key that is there was replaced")
	}
}
