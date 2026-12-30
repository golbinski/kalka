package core

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/copies"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/store"
)

func init() {
	MissingGrace, CopySettle = 60*time.Millisecond, 20*time.Millisecond
	SweepEvery, FolderEvery = time.Second, 50*time.Millisecond
}

func (n *node) copiesDir() string { return filepath.Join(n.cfgDir, "copies") }

// lookNow looks at the folder until nothing is left to settle.
func (n *node) lookNow() {
	n.w.t.Helper()
	for range 60 {
		if !n.d.look() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	n.w.t.Fatal("the folder does not settle")
}

func (n *node) trash() []TrashItem {
	n.w.t.Helper()
	items, err := n.d.Trash("")
	if err != nil {
		n.w.t.Fatal(err)
	}
	return items
}

// kept is a team of Ewa and Jan whose kalkas keep copies, with one
// document of two versions, a comment and an unreleased edit of Ewa's.
type kept struct {
	ewa, jan *node
	id, path string
}

func keptTeam(t *testing.T) kept {
	t.Helper()
	_, ns := teamOfN(t, "ewa@library.example", "jan@library.example")
	x := kept{ewa: ns[0], jan: ns[1]}
	for _, n := range ns {
		n.stop()
		n.keep = KeepDays
		n.start()
	}
	x.ewa.write("personal/holds.md", "# Hold notices\n\n## Context\n\nMembers wait for a copy.\n\n## Plan\n\nWrite to the member who is next.\n")
	r, err := x.ewa.d.Publish(x.ewa.path("personal/holds.md"), "", "")
	if err != nil {
		t.Fatal(err)
	}
	x.path = r.Path
	f, _ := x.ewa.d.Store.Load(x.path)
	x.id = f.Doc.KalkaID()
	x.ewa.comment("parcels/holds.md", "plan", "How long do we wait?")
	editFile(t, x.ewa, x.path, "Write to the member", "Send a message to the member")
	x.ewa.release(x.path, "")
	for range 2 {
		x.ewa.replicate(x.jan)
	}
	editFile(t, x.ewa, x.path, "Members wait", "Members and branches wait")
	for _, n := range ns {
		n.lookNow()
	}
	return x
}

// whole fails unless n's document has its keys, both releases, the comment
// and want.
func (x kept) whole(t *testing.T, n *node, want string) *bp.Document {
	t.Helper()
	p, doc := n.teamFile(x.id)
	if doc == nil {
		t.Fatalf("%s does not have the document", n.email)
	}
	comments := 0
	for _, e := range entriesOf(doc) {
		if e.Kind == bp.KindComment {
			comments++
		}
	}
	if head, _ := merge.Releases(entriesOf(doc), x.id, heldOf(n).team()).Head(); head.Release.Version != 2 || comments != 1 || doc.Team() != "parcels" {
		t.Fatalf("%s is not whole:\n%s", p, doc.Bytes())
	}
	if !strings.Contains(doc.Body(), want) {
		t.Fatalf("%s does not have %q:\n%s", p, want, doc.Body())
	}
	return doc
}

// A team document that is deleted by hand is back at once, with its
// unreleased edits, and nobody has to be online (spec 14.2).
//
// kalka: kalka.documents#text-is-kept
func TestDeletedTeamFileIsPutBack(t *testing.T) {
	x := keptTeam(t)
	x.jan.stop()
	notices := noticesOf(t, x.ewa)
	if err := os.Remove(x.path); err != nil {
		t.Fatal(err)
	}
	x.ewa.lookNow()
	x.whole(t, x.ewa, "Members and branches wait")
	if ns := notices(); kinds(ns) != NoticePutBack {
		t.Errorf("notices: %v", ns)
	}
	// An emptied file is the same.
	if err := os.WriteFile(x.path, []byte("  \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ewa.lookNow()
	x.whole(t, x.ewa, "Members and branches wait")
	if got := len(x.ewa.d.Store.List()); got != 1 {
		t.Errorf("%d files", got)
	}
	if len(x.ewa.trash()) != 0 {
		t.Errorf("the trash has %v", x.ewa.trash())
	}
}

// A teammate's copy that arrives before kalka has looked does not cost the
// unreleased edits.
func TestCopyArrivesBeforeTheLook(t *testing.T) {
	x := keptTeam(t)
	x.jan.comment("parcels/holds.md", "", "One more thing.")
	x.ewa.d.keep.looking.Lock() // no look in between
	if err := os.Remove(x.path); err != nil {
		t.Fatal(err)
	}
	x.ewa.replicate(x.jan)
	x.ewa.d.keep.looking.Unlock()
	_, doc := x.ewa.teamFile(x.id)
	if doc == nil || !strings.Contains(doc.Body(), "Members and branches wait") || !strings.Contains(string(doc.Bytes()), "One more thing.") {
		t.Fatalf("the edits or the comment are lost: %v", doc)
	}
}

// An agent writes the whole file, without keys and review: both go back
// round the new text, and the old one is an earlier copy.
//
// kalka: kalka.documents#text-is-kept, kalka.documents#copies-decide-nothing
func TestOverwrittenTeamFileKeepsItsReview(t *testing.T) {
	x := keptTeam(t)
	notices := noticesOf(t, x.ewa)
	if err := os.WriteFile(x.path, []byte("---\nstatus: new\n---\n# Hold notices\n\nAll new, by an agent.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ewa.lookNow()
	doc := x.whole(t, x.ewa, "All new, by an agent.")
	if v, _ := doc.Frontmatter().Get("status"); v != "new" {
		t.Errorf("the text's own key is lost: %q", v)
	}
	if ts := x.ewa.d.teamDocState(x.path, doc); !ts.Unrel || ts.Version != 2 || !ts.CanAct {
		t.Errorf("not an unreleased edit: %+v", ts)
	}
	if ns := notices(); kinds(ns) != NoticeWrapped {
		t.Errorf("notices: %v", ns)
	}
	list, err := x.ewa.d.EarlierCopies(x.path)
	if err != nil || len(list.Copies) == 0 || !list.CanRestore {
		t.Fatalf("earlier copies: %+v, %v", list, err)
	}
	txt, err := x.ewa.d.EarlierText(x.path, list.Copies[0].Date)
	if err != nil || !strings.Contains(txt.Text, "Members and branches wait") || !strings.Contains(txt.Now, "by an agent") {
		t.Fatalf("%+v, %v", txt, err)
	}
	// Restore, and Restore again to undo it.
	if _, err := x.ewa.d.EarlierRestore(x.path, list.Copies[0].Date); err != nil {
		t.Fatal(err)
	}
	x.whole(t, x.ewa, "Members and branches wait")
	list, _ = x.ewa.d.EarlierCopies(x.path)
	if _, err := x.ewa.d.EarlierRestore(x.path, list.Copies[0].Date); err != nil {
		t.Fatal(err)
	}
	x.whole(t, x.ewa, "All new, by an agent.")
}

// A code fence that is never closed takes the review log into the text.
// kalka leaves the file as it is, however often it looks.
func TestUnclosedFenceIsLeftAlone(t *testing.T) {
	x := keptTeam(t)
	raw, _ := os.ReadFile(x.path)
	for _, text := range []string{
		strings.Replace(string(raw), "## Plan", "~~~\n\n## Plan", 1),
		"# Hold notices\n\n~~~\nAll new, by an agent.\n",
	} {
		if err := os.WriteFile(x.path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		x.ewa.lookNow()
		x.ewa.lookNow()
		if now, _ := os.ReadFile(x.path); string(now) != text {
			t.Fatalf("kalka wrote\n%s", now)
		}
	}
	if err := os.WriteFile(x.path, []byte("# Hold notices\n\nAll new, by an agent.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ewa.lookNow()
	x.whole(t, x.ewa, "All new, by an agent.")
}

// The review log is gone and the owner releases at once: the version gets
// the next number, and the teammate takes it.
//
// kalka: kalka.documents#version-once
func TestVersionIsReleasedOnce(t *testing.T) {
	x := keptTeam(t)
	cut := func(n *node, p string) {
		t.Helper()
		f, err := n.d.Store.Load(p)
		if err != nil {
			t.Fatal(err)
		}
		only, err := store.PlanOnly(f.Doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, only, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cut(x.ewa, x.path)
	if r := x.ewa.release(x.path, ""); r.Version != 3 {
		t.Fatalf("released version %d", r.Version)
	}
	x.ewa.replicate(x.jan)
	if l := x.jan.head(x.id); l.Release.Version != 3 {
		t.Fatalf("jan has version %d", l.Release.Version)
	}

	// Without copies the kept versions alone are enough to refuse it.
	if err := x.ewa.d.SetKeepCopies(KeepOff); err != nil {
		t.Fatal(err)
	}
	x.ewa.edit("parcels/holds.md", "Send a message", "Send a letter")
	cut(x.ewa, x.path)
	for what, do := range map[string]func() error{
		"release": func() error { _, err := x.ewa.d.Release(x.path, "", nil); return err },
		"approve": func() error { _, err := x.ewa.d.Approve(x.path, "", nil); return err },
		"handoff": func() error { _, err := x.ewa.d.Handoff(x.path, x.jan.email); return err },
		"publish": func() error { _, err := x.ewa.d.Publish(x.path, "", ""); return err },
		"delete":  func() error { return x.ewa.d.Delete(x.path) },
	} {
		if err := do(); KindOf(err) != KindEntriesMissing {
			t.Errorf("%s: %v", what, err)
		}
	}
	x.ewa.replicate(x.jan)
	x.ewa.edit("parcels/holds.md", "Send a message", "Send a card")
	if r := x.ewa.release(x.path, ""); r.Version != 4 {
		t.Errorf("after the sync: version %d", r.Version)
	}
}

// A draft that is deleted is in the Trash, also when kalka was not
// running; a rename and a file that is saved by renaming are nothing.
//
// kalka: kalka.documents#text-is-kept
func TestDraftInTheTrash(t *testing.T) {
	n := newWorld(t).keeping("ewa@library.example")
	n.write("personal/a.md", "# Hold notices\n\nOne.\n")
	n.write("personal/b.md", "---\nkalka_id: 7b0b3f5e-2c1a-4d8e-9f3b-1a2b3c4d5e6f\n---\n# Returns\n\nTwo.\n")
	n.lookNow()
	notices := noticesOf(t, n)

	os.MkdirAll(n.path("personal/sub"), 0o755)
	os.Rename(n.path("personal/a.md"), n.path("personal/sub/a.md"))
	os.Rename(n.path("personal/b.md"), n.path("personal/returns.md"))
	n.write("personal/returns.md", n.read("personal/returns.md")+"\nMore.\n")
	n.lookNow()
	n.write("personal/returns.md.new", "---\nkalka_id: 7b0b3f5e-2c1a-4d8e-9f3b-1a2b3c4d5e6f\n---\n# Returns\n\nSaved.\n")
	os.Remove(n.path("personal/returns.md"))
	n.d.look()
	os.Rename(n.path("personal/returns.md.new"), n.path("personal/returns.md"))
	n.lookNow()
	if ns, tr := notices(), n.trash(); len(ns) != 0 || len(tr) != 0 {
		t.Fatalf("notices %v, trash %v", ns, tr)
	}

	n.stop()
	os.Remove(n.path("personal/sub/a.md"))
	os.Remove(n.path("personal/returns.md"))
	n.start()
	n.lookNow()
	tr := n.trash()
	if len(tr) != 2 || tr[0].What != TrashDeleted || !tr[0].CanRestore || tr[0].Until.IsZero() || tr[0].ID == tr[1].ID {
		t.Fatalf("trash %+v", tr)
	}
	n.write("personal/returns.md", "# Something else\n")
	n.lookNow()
	for _, it := range tr {
		if _, err := n.d.TrashRestore(it.ID); err != nil {
			t.Fatal(err)
		}
	}
	n.lookNow()
	if !strings.Contains(n.read("personal/sub/a.md"), "One.") || !strings.Contains(n.read("personal/returns-1.md"), "Saved.") || len(n.trash()) != 0 {
		t.Fatalf("not restored: %v, trash %v", n.d.Store.List(), n.trash())
	}
}

// Many changes at once make one notice.
func TestOneNoticeForMany(t *testing.T) {
	n := newWorld(t).keeping("ewa@library.example")
	for i := range 50 {
		n.write("personal/"+string(rune('a'+i%26))+strings.Repeat("x", i/26)+".md", "# Draft "+strings.Repeat("i", i+1)+"\n\nText.\n")
	}
	n.lookNow()
	events, stop := n.d.bus.Watch()
	defer stop()
	got := make(chan []Notice)
	go func() {
		var ns []Notice
		for e := range events {
			if nt, ok := e.Data.(Notice); ok {
				ns = append(ns, nt)
			} else if e.Type == "done" {
				break
			}
		}
		got <- ns
	}()
	drafts, _ := filepath.Glob(n.path("personal/*.md"))
	// At once, for kalka: a look of its own between two deletions on a slow
	// disk would tell of the first ones alone.
	n.d.keep.looking.Lock()
	for _, p := range drafts {
		os.Remove(p)
	}
	n.write("personal/stays.md", "# Stays\n")
	n.d.keep.looking.Unlock()
	n.lookNow()
	n.d.bus.Publish(BusEvent{Type: "done"})
	if ns := <-got; kinds(ns) != NoticeTrashed || len(ns[0].Trash) != 50 {
		t.Fatalf("notices: %v", kinds(ns))
	}
}

// The team log and .kalka are put back; the whole folder is asked about,
// and its team is still named.
//
// kalka: kalka.teams#gone-team-is-named
func TestTeamFolderGone(t *testing.T) {
	x := keptTeam(t)
	n := x.ewa
	dir := filepath.Join(n.folder, "parcels")
	team := n.team()
	os.Remove(filepath.Join(dir, "parcels-team.log"))
	os.RemoveAll(filepath.Join(dir, ".kalka"))
	n.lookNow()
	n.lookNow()
	if n.team() != team || len(n.d.snaps(heldOf(n)).Versions(x.id)) != 2 {
		t.Fatal("the log or the released versions are not back")
	}
	notices := noticesOf(t, n)
	os.RemoveAll(dir)
	n.lookNow()
	if ns := notices(); len(ns) != 0 || len(n.d.teamDirs()) != 0 {
		t.Fatalf("notices %v, teams %v", ns, n.d.teamDirs())
	}
	vs := n.d.Teams()
	if len(vs) != 1 || !vs[0].Gone || vs[0].Name != "parcels" || vs[0].Waiting != 1 {
		t.Fatalf("teams %+v", vs)
	}
	if ws, _ := n.d.Waiting(""); len(ws) != 1 || ws[0].Kind != WaitTeamGone {
		t.Fatalf("waiting %+v", ws)
	}
	if _, err := n.d.CreateTeam("parcels"); KindOf(err) != KindTeamNameTaken {
		t.Fatalf("a new team of the name: %v", err)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("something made the folder again")
	}
	tr := n.trash()
	if len(tr) != 1 || tr[0].What != TrashTeamFolder || !tr[0].Until.IsZero() {
		t.Fatalf("trash %+v", tr)
	}
	if r, err := n.d.TrashRestore(tr[0].ID); err != nil || r.Docs != 1 || len(r.Left) > 0 {
		t.Fatalf("%+v, %v", r, err)
	}
	n.lookNow()
	x.whole(t, n, "Members and branches wait")
	if n.team() != team || len(n.d.goneless()) != 0 {
		t.Fatal("the team is not back")
	}

	os.RemoveAll(dir)
	n.lookNow()
	if err := n.d.TrashDelete(n.trash()[0].ID); err != nil {
		t.Fatal(err)
	}
	n.lookNow()
	if len(n.d.Teams()) != 0 || len(n.trash()) != 0 {
		t.Fatalf("teams %+v, trash %+v", n.d.Teams(), n.trash())
	}
	if _, err := n.d.CreateTeam("parcels"); err != nil {
		t.Fatal(err)
	}
}

func (d *Node) goneless() []GoneTeam { return d.keep.goneTeams() }

// moveFolder moves the blueprint folder while kalka runs. Windows renames
// no folder that is watched, so there kalka is stopped meanwhile.
func (n *node) moveFolder(from, to string) {
	n.w.t.Helper()
	if runtime.GOOS == "windows" {
		n.stop()
		defer n.start()
	}
	if err := os.Rename(from, to); err != nil {
		n.w.t.Fatal(err)
	}
}

// Without its blueprint folder kalka writes nothing, and goes on when it
// is back, or restores it.
func TestBlueprintFolderGone(t *testing.T) {
	x := keptTeam(t)
	n := x.ewa
	n.write("personal/draft.md", "# Draft\n\nText.\n")
	n.lookNow()
	away := n.folder + "-elsewhere"
	n.moveFolder(n.folder, away)
	n.lookNow()
	if st := n.d.State(); !st.FolderAway || st.Copies != 2 {
		t.Fatalf("status %+v", st)
	}
	if _, err := n.d.CreateTeam("lib"); err == nil {
		t.Fatal("a team was made without the folder")
	}
	if _, err := os.Stat(n.folder); err == nil {
		t.Fatal("something made the folder")
	}
	// An empty folder in its place is where a drive is not connected.
	os.Mkdir(n.folder, 0o755)
	n.lookNow()
	if !n.d.State().FolderAway || len(n.trash()) != 1 {
		t.Fatalf("an empty folder counts as the folder: %v", n.trash())
	}
	os.Remove(n.folder)
	n.moveFolder(away, n.folder)
	n.lookNow()
	x.whole(t, n, "Members and branches wait")
	if n.d.State().FolderAway || len(n.trash()) != 0 {
		t.Fatalf("not back: %v", n.trash())
	}

	n.stop()
	os.RemoveAll(n.folder)
	n.start()
	n.lookNow()
	if !n.d.State().FolderAway {
		t.Fatal("a start without the folder does not say so")
	}
	if _, err := n.d.TrashRestore(folderID); err != nil {
		t.Fatal(err)
	}
	n.lookNow()
	x.whole(t, n, "Members and branches wait")
	if n.read("personal/draft.md") != "# Draft\n\nText.\n" || n.d.State().FolderAway {
		t.Fatal("not everything is back")
	}

	other := t.TempDir()
	if err := n.d.UseFolder(other); err != nil {
		t.Fatal(err)
	}
	n.lookNow()
	if len(n.d.Teams()) != 0 || len(n.trash()) != 0 {
		t.Fatal("the other folder has the first one's teams or trash")
	}
}

// A document deleted for the team comes back as a new one, from the Trash
// and by publishing its last copy.
func TestRestoreForTeam(t *testing.T) {
	x := keptTeam(t)
	if err := x.ewa.d.Delete(x.path); err != nil {
		t.Fatal(err)
	}
	x.ewa.replicate(x.jan)
	x.ewa.lookNow()
	x.jan.lookNow()
	tr := x.jan.trash()
	if len(tr) != 1 || tr[0].What != TrashTeam || !tr[0].CanRestore || !tr[0].NewID || !strings.HasPrefix(tr[0].By, "ewa@") {
		t.Fatalf("trash %+v", tr)
	}
	r, err := x.jan.d.TrashRestore(tr[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	x.jan.replicate(x.ewa)
	f, _ := x.jan.d.Store.Load(r.Path)
	if f.Doc.KalkaID() == x.id || x.ewa.head(f.Doc.KalkaID()).Release.Version != 1 {
		t.Fatalf("not a new document: %s", f.Raw)
	}

	copyOf, err := os.ReadFile(x.ewa.d.teamTrash()[0].file)
	if err != nil {
		t.Fatal(err)
	}
	for i, at := range []string{"personal/again.md", "parcels/again2.md"} {
		x.ewa.write(at, string(copyOf))
		res, err := x.ewa.d.Publish(x.ewa.path(at), "parcels", "")
		if err != nil || !res.NewID || res.Version != 1 {
			t.Fatalf("%d: %+v, %v", i, res, err)
		}
	}
}

// The days: what is past them goes, the last text of a file that is there
// stays, and a clock that jumps takes nothing away.
//
// kalka: kalka.documents#text-is-kept
func TestDaysOfCopies(t *testing.T) {
	root, folder := t.TempDir(), "/library"
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s := copies.Open(root, folder, now)
	keep := func(rel, text string) {
		t.Helper()
		if err := s.Keep(rel, []byte(text), now, now); err != nil {
			t.Fatal(err)
		}
	}
	s.Count(now)
	keep("personal/a.md", "# A\n\nMorning.\n")
	keep("personal/a.md", "# A\n\nNoon, and more.\n")
	keep("personal/a.md", "# A\n\nEvening, and more.\n") // the second change of the day
	keep("personal/a.md", "#\n")                         // an accident
	if es := s.EarlierOf("personal/a.md"); len(es) != 2 {
		t.Fatalf("earlier copies %v", es)
	}
	keep("x/a.md", "# X\n")
	keep("y/a.md", "# Y\n")
	for _, rel := range []string{"x/a.md", "y/a.md"} {
		if _, err := s.ToTrash(rel, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	// A year forward, a year back, a month off.
	for _, jump := range []time.Duration{365 * 24 * time.Hour, -365 * 24 * time.Hour, 31 * 24 * time.Hour} {
		now = now.Add(jump)
		s = copies.Open(root, folder, now)
		s.Count(now)
		s.Expire(30)
		s.Save()
		if len(s.Trash()) != 2 || len(s.EarlierOf("personal/a.md")) != 2 {
			t.Fatalf("a jump of %v takes a text away", jump)
		}
	}
	for range 30 {
		now = now.Add(24 * time.Hour)
		s.Count(now)
	}
	if s.Older(30) != 4 || s.Older(KeepForever) != 0 {
		t.Fatalf("%d are past 30 days", s.Older(30))
	}
	s.Expire(30)
	if raw, ok := s.Text("personal/a.md"); !ok || string(raw) != "#\n" || len(s.Trash()) != 0 || len(s.EarlierOf("personal/a.md")) != 0 {
		t.Fatal("the last text is gone, or something past its days is not")
	}
	// A lost index is made again from the files.
	keep("personal/b.md", "# B\n")
	keep("personal/a.md", "# A again\n\nLong enough.\n")
	gone, _ := s.ToTrash("personal/b.md", now)
	s.Save()
	os.Remove(filepath.Join(s.Dir(), "index.json"))
	s = copies.Open(root, folder, now)
	if raw, ok := s.TrashText(gone.ID); !ok || string(raw) != "# B\n" || len(s.EarlierOf("personal/a.md")) != 1 || len(s.Files()) != 1 {
		t.Fatalf("not made again: %v %v", s.Files(), s.Trash())
	}
}

// Off leaves no text outside the folder; copies that cannot be written are
// said, and kalka works on.
func TestCopiesOffAndBroken(t *testing.T) {
	x := keptTeam(t)
	n := x.ewa
	texts := func() (out []string) { // but the key's
		_ = filepath.WalkDir(n.copiesDir(), func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() && e.Name() != "identity.key" {
				out = append(out, p)
			}
			return nil
		})
		return out
	}
	if len(texts()) == 0 {
		t.Fatal("there are no copies")
	}
	if c := n.d.CopiesOver(KeepOff); c == 0 {
		t.Fatal("off removes nothing")
	}
	if err := n.d.SetKeepCopies(KeepOff); err != nil {
		t.Fatal(err)
	}
	n.write("personal/draft.md", "# Draft\n")
	n.lookNow()
	if got := texts(); len(got) != 0 {
		t.Fatalf("still there: %v", got)
	}
	// Then a teammate brings a team file back, and kalka says it waits.
	notices := noticesOf(t, n)
	os.Remove(x.path)
	for slices.ContainsFunc(n.d.Store.List(), func(i store.Info) bool { return i.KalkaID == x.id }) {
		time.Sleep(20 * time.Millisecond)
	}
	n.lookNow()
	if ns := notices(); kinds(ns) != NoticeMissing || len(n.d.Teams()[0].Missing) != 1 {
		t.Fatalf("notices %v, %+v", kinds(ns), n.d.Teams()[0].Missing)
	}
	n.replicate(x.jan)
	n.lookNow()
	if len(n.d.Teams()[0].Missing) != 0 {
		t.Fatal("still missing")
	}

	os.RemoveAll(n.copiesDir())
	if err := os.WriteFile(n.copiesDir(), []byte("in the way"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := n.d.SetKeepCopies(7); err != nil {
		t.Log(err)
	}
	n.lookNow()
	if n.d.State().CopiesError == "" {
		t.Fatal("nothing is said of copies that cannot be written")
	}
	n.edit("parcels/holds.md", "Send a message", "Send a card")
	n.release(x.path, "")
	os.Remove(n.copiesDir())
	n.write("personal/draft.md", "# Draft two\n")
	n.lookNow()
	n.lookNow()
	if st := n.d.State(); st.CopiesError != "" {
		t.Fatalf("still said: %s", st.CopiesError)
	}
}

func (w *world) keeping(email string) *node {
	n := w.node(email)
	n.stop()
	n.keep = KeepDays
	n.start()
	return n
}

// Edits that a release took the place of go back into the document.
func TestRestoreReplacedEdits(t *testing.T) {
	x := keptTeam(t)
	p := x.jan.path("parcels/holds.md")
	editFile(t, x.jan, p, "Members wait", "Everybody waits")
	x.ewa.release(x.path, "")
	x.ewa.replicate(x.jan)
	tr := x.jan.trash()
	if len(tr) != 1 || tr[0].What != TrashReplaced || tr[0].CanRestore {
		t.Fatalf("trash %+v", tr) // jan does not own it: the text can be read
	}
	if txt, err := x.jan.d.TrashText(tr[0].ID); err != nil || !strings.Contains(txt.Text, "Everybody waits") {
		t.Fatalf("%v", err)
	}
	var e *Error
	if _, err := x.jan.d.TrashRestore(tr[0].ID); !errors.As(err, &e) || e.Kind != KindNotOwner {
		t.Fatalf("%v", err)
	}
	if err := x.jan.d.TrashDelete(tr[0].ID); err != nil || slices.ContainsFunc(x.jan.trash(), func(i TrashItem) bool { return i.ID == tr[0].ID }) {
		t.Fatalf("not deleted: %v", err)
	}
}
