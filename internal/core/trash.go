package core

// The Trash (spec 14.2): one list of what was deleted or replaced. It holds
// nothing itself: the copies outside the folder and each team's own
// .kalka/trash do.

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/golbinski/kalka/internal/addr"
	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/copies"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/store"
)

// What happened to a text in the Trash.
const (
	TrashDeleted    = "deleted"     // its file was deleted from the folder
	TrashTeam       = "team"        // it was deleted for the team
	TrashReplaced   = "replaced"    // unreleased edits a release took the place of
	TrashTeamFolder = "team-folder" // the whole folder of a team is gone
	TrashFolder     = "folder"      // the blueprint folder is gone
)

// TrashItem is one row of the Trash.
type TrashItem struct {
	ID    string `json:"id"`
	What  string `json:"what"`
	Title string `json:"title"`
	// Rel is where the file was, in the folder; Team the team's name, ""
	// in Personal.
	Rel  string `json:"rel,omitempty"`
	Team string `json:"team,omitempty"`
	// By deleted it for the team, or released what replaced it.
	By string    `json:"by,omitempty"`
	At time.Time `json:"at"`
	// Until is when it is removed; not set, it stays until somebody
	// deletes it for good.
	Until time.Time `json:"until,omitzero"`
	// CanRestore: the local user may bring it back. NewID says that it
	// comes back as a new document, and Children names the documents whose
	// parent is the old one.
	CanRestore bool     `json:"can_restore"`
	NewID      bool     `json:"new_id,omitempty"`
	Children   []string `json:"children,omitempty"`
	// Docs is how many documents a folder had.
	Docs int `json:"docs,omitempty"`

	kalkaID string
	file    string // in a team's own trash
	dir     string // team-folder: its name
}

// teamTrashed is a text in a team's own trash.
type teamTrashed struct {
	team          teamDir
	file, mark    string
	base, kalkaID string // the name it had; the start of the id, or ""
	replaced      bool
	at            time.Time
}

var displacedName = regexp.MustCompile(`^(.*)\.displaced-(\d{8}T\d{6}Z)(-\d+)?\.md$`)
var lastCopyName = regexp.MustCompile(`^(.*)\.([0-9a-f]{8})\.md$`)

// teamTrash lists the texts in the teams' own trash. The copies of
// declined transfers there belong to the transfer, and are not among them.
func (d *Node) teamTrash() []teamTrashed {
	var out []teamTrashed
	for _, t := range d.teamDirs() {
		dir := trashDir(&held{dir: t})
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			x := teamTrashed{team: t, file: filepath.Join(dir, e.Name()), mark: filepath.Base(t.Dir) + "/" + e.Name()}
			if st, err := e.Info(); err == nil {
				x.at = st.ModTime()
			}
			if m := displacedName.FindStringSubmatch(e.Name()); m != nil {
				x.base, x.replaced = m[1], true
				if at, err := time.Parse("20060102T150405Z", m[2]); err == nil {
					x.at = at
				}
			} else if m := lastCopyName.FindStringSubmatch(e.Name()); m != nil {
				x.base, x.kalkaID = m[1], m[2]
			} else {
				continue
			}
			out = append(out, x)
		}
	}
	return out
}

// until is when something counted for age seconds is removed.
func (d *Node) until(age int64) time.Time {
	days := d.keep.keepDays()
	if days <= 0 {
		return time.Time{}
	}
	left := max(int64(days)*24*60*60-age, 0)
	return d.now().UTC().Add(time.Duration(left) * time.Second)
}

// folderID is the row of the blueprint folder in the Trash, when it is
// gone.
const folderID = "folder"

// Trash lists what can be brought back in a scope: "" for everything,
// "personal", or a team by name or hash. The latest is first.
func (d *Node) Trash(scope string) ([]TrashItem, error) {
	out := []TrashItem{}
	away, docs, _ := d.keep.status()
	if away {
		if docs > 0 {
			out = append(out, TrashItem{ID: folderID, What: TrashFolder, Title: d.Store.Dir(), At: d.now().UTC(), CanRestore: true, Docs: docs})
		}
		return out, nil
	}
	gone := d.keep.goneTeams()
	in := func(team string) bool { return scope == "" || team == "" && scope == store.PersonalDir }
	if scope != "" && scope != store.PersonalDir {
		i := slices.IndexFunc(gone, func(g GoneTeam) bool { return g.Name == scope || g.Team == scope })
		var name string
		if i >= 0 {
			name = gone[i].Name
		} else {
			t, err := d.findTeam(scope)
			if err != nil {
				return nil, err
			}
			name = t.Name
		}
		in = func(team string) bool { return team == name }
	}
	for _, g := range gone {
		if in(g.Name) {
			out = append(out, TrashItem{ID: copies.ShortID(g.Team), What: TrashTeamFolder, Title: g.Name, Team: g.Name, At: g.Since, CanRestore: true, Docs: g.Docs, dir: g.Dir})
		}
	}
	set := d.keep.copies()
	if set != nil {
		for _, t := range set.Trash() {
			team := ""
			if dir, ok := d.teamDirAt(filepath.Join(d.Store.Dir(), filepath.FromSlash(t.Rel))); ok {
				team = dir.Name
			}
			if in(team) {
				out = append(out, TrashItem{ID: t.ID, What: TrashDeleted, Title: titleOf(t), Rel: t.Rel, Team: team, At: t.At,
					Until: d.until(set.Age(t.Since)), CanRestore: true, kalkaID: t.KalkaID})
			}
		}
	}
	for _, x := range d.teamTrash() {
		if !in(x.team.Name) {
			continue
		}
		if it, ok := d.teamItem(x); ok {
			if set != nil {
				it.Until = d.until(set.Mark(x.mark))
			}
			out = append(out, it)
		}
	}
	slices.SortStableFunc(out, func(a, b TrashItem) int { return b.At.Compare(a.At) })
	return out, nil
}

// teamItem is the row of a text in a team's own trash. A document moved to
// another team lives on there, so it has none.
func (d *Node) teamItem(x teamTrashed) (TrashItem, bool) {
	raw, err := os.ReadFile(x.file)
	if err != nil {
		return TrashItem{}, false
	}
	doc, err := bp.Parse(raw)
	if err != nil {
		return TrashItem{}, false
	}
	id := doc.KalkaID()
	it := TrashItem{ID: copies.ShortID(x.mark), What: TrashTeam, Title: cmp.Or(doc.Title(), x.base), Rel: filepath.Base(x.team.Dir) + "/" + x.base + ".md",
		Team: x.team.Name, At: x.at.UTC(), kalkaID: id, file: x.file}
	h, err := d.heldTeam(x.team.Team)
	if err != nil {
		return TrashItem{}, false
	}
	member := h.isMember(d.self.Email, d.pub)
	if x.replaced {
		it.What = TrashReplaced
		f, err := d.Store.FindIn(h.dir.Dir, id)
		it.CanRestore = member && err == nil && f != nil && d.ownsAt(f.Path, f.Doc)
		return it, true
	}
	td, ok := d.replicaDoc(h, id)
	if !ok || !td.tomb || td.pending || td.doc.MovedTo() != "" {
		return TrashItem{}, false
	}
	if head, ok := td.chain.Head(); ok {
		it.By = head.Entry.Author
		if at, err := time.Parse(bp.TimeLayout, head.Entry.Timestamp); err == nil {
			it.At = at
		}
	}
	it.CanRestore, it.NewID = member, true
	for _, in := range d.Store.List() {
		if in.Parent == id && in.Scope == filepath.Base(x.team.Dir) {
			it.Children = append(it.Children, cmp.Or(in.Title, in.Rel))
		}
	}
	return it, true
}

func (d *Node) trashItem(id string) (TrashItem, error) {
	items, err := d.Trash("")
	if err != nil {
		return TrashItem{}, err
	}
	for _, it := range items {
		if it.ID == id {
			return it, nil
		}
	}
	return TrashItem{}, fmt.Errorf("there is no %q in the Trash; `%s trash` lists what is", id, name.Binary)
}

// TrashText is a text in the Trash, to read before it is brought back.
type TrashText struct {
	TrashItem
	Text string `json:"text"`
}

// TrashText reads one text.
func (d *Node) TrashText(id string) (TrashText, error) {
	it, err := d.trashItem(id)
	if err != nil {
		return TrashText{}, err
	}
	raw, err := d.trashRaw(it)
	return TrashText{TrashItem: it, Text: string(raw)}, err
}

func (d *Node) trashRaw(it TrashItem) ([]byte, error) {
	switch {
	case it.file != "":
		return os.ReadFile(it.file)
	case it.What == TrashDeleted:
		if raw, ok := d.keep.copies().TrashText(it.ID); ok {
			return raw, nil
		}
		return nil, fs.ErrNotExist
	}
	return nil, nil
}

// Restored is what came back.
type Restored struct {
	Path  string `json:"path,omitempty"`
	Rel   string `json:"rel,omitempty"`
	Title string `json:"title"`
	What  string `json:"what"`
	// NewID: it is a new document, and Children still name the old one.
	NewID    bool     `json:"new_id,omitempty"`
	Children []string `json:"children,omitempty"`
	Docs     int      `json:"docs,omitempty"`
	// Left are the files that could not be written.
	Left []string `json:"left,omitempty"`
}

// TrashRestore brings one thing back from the Trash.
func (d *Node) TrashRestore(id string) (Restored, error) {
	it, err := d.trashItem(id)
	if err != nil {
		return Restored{}, err
	}
	r := Restored{Title: it.Title, What: it.What, NewID: it.NewID, Children: it.Children}
	if !it.CanRestore {
		return r, &Error{Kind: KindNotOwner, Msg: fmt.Sprintf("only the owner of “%s” can put this text back into it; `%s trash show %s` prints it", it.Title, name.Binary, it.ID)}
	}
	switch it.What {
	case TrashFolder:
		r.Docs, r.Left, err = d.restoreFolder()
	case TrashTeamFolder:
		r.Docs, r.Left, err = d.restoreBelow(it.dir)
	case TrashDeleted:
		r.Path, err = d.restoreDeleted(it)
	case TrashReplaced:
		r.Path, err = d.restoreReplaced(it)
	case TrashTeam:
		r.Path, err = d.restoreForTeam(it)
	}
	if err != nil {
		return r, err
	}
	if r.Path != "" {
		r.Rel = d.rel(r.Path)
	}
	d.logf("restored %s from the Trash", it.Title)
	d.bus.Publish(BusEvent{Type: "trash"})
	d.keep.poke()
	return r, nil
}

// TrashDelete deletes one thing from the Trash for good.
func (d *Node) TrashDelete(id string) error {
	it, err := d.trashItem(id)
	if err != nil {
		return err
	}
	set := d.keep.copies()
	switch it.What {
	case TrashFolder:
		return errors.New("the copies of the whole folder are not deleted here: switch Keep copies for to off")
	case TrashTeamFolder:
		d.keep.looking.Lock()
		err = errors.Join(set.DropBelow(it.dir), set.Save())
		d.keep.forgetAbsent(it.dir + "/")
		d.keep.mu.Lock()
		d.keep.gone = slices.DeleteFunc(d.keep.gone, func(g GoneTeam) bool { return g.Dir == it.dir })
		d.keep.mu.Unlock()
		d.keep.looking.Unlock()
		d.bus.Publish(BusEvent{Type: "teams"})
		d.bus.Publish(BusEvent{Type: "waiting"})
	case TrashDeleted:
		err = errors.Join(set.DropTrash(id), set.Save())
	default:
		err = os.Remove(it.file)
	}
	if err == nil {
		d.logf("deleted %s from the Trash for good", it.Title)
		d.bus.Publish(BusEvent{Type: "trash"})
	}
	return err
}

// restoreDeleted puts a file back where it was, with a number when the
// name is taken.
func (d *Node) restoreDeleted(it TrashItem) (string, error) {
	set := d.keep.copies()
	raw, err := d.trashRaw(it)
	if err != nil {
		return "", err
	}
	p := filepath.Join(d.Store.Dir(), filepath.FromSlash(it.Rel))
	if it.kalkaID != "" {
		scope := ""
		if t, ok := d.teamDirAt(p); ok {
			scope = t.Dir
		}
		if f, err := d.Store.FindIn(scope, it.kalkaID); err != nil {
			return "", err
		} else if f != nil {
			return "", fmt.Errorf("the document is in the folder already: %s", d.rel(f.Path))
		}
	}
	stem := strings.TrimSuffix(p, path.Ext(p))
	for i := 0; ; i++ {
		at := p
		if i > 0 {
			at = fmt.Sprintf("%s-%d%s", stem, i, path.Ext(p))
		}
		err := d.Store.PutBack(at, raw, nil)
		if errors.Is(err, fsutil.ErrChanged) {
			continue // taken
		}
		if err != nil {
			return "", err
		}
		return at, errors.Join(set.DropTrash(it.ID), set.Save())
	}
}

// restoreReplaced puts edits that a release took the place of back into
// the document, as unreleased edits.
func (d *Node) restoreReplaced(it TrashItem) (string, error) {
	raw, err := d.trashRaw(it)
	if err != nil {
		return "", err
	}
	h, err := d.heldTeam(it.teamHash(d))
	if err != nil {
		return "", err
	}
	f, err := d.Store.FindIn(h.dir.Dir, it.kalkaID)
	if err != nil {
		return "", err
	}
	if f == nil {
		return "", fmt.Errorf("“%s” is not in the folder any more, so its edits have no place to go", it.Title)
	}
	if err := d.putText(f.Path, raw); err != nil {
		return "", err
	}
	return f.Path, os.Remove(it.file)
}

func (it TrashItem) teamHash(d *Node) string {
	for _, t := range d.teamDirs() {
		if t.Name == it.Team {
			return t.Team
		}
	}
	return ""
}

// restoreForTeam makes a new document from the last copy of one that was
// deleted for the team, and publishes it. No release over a deletion
// counts, so the old one cannot come back.
func (d *Node) restoreForTeam(it TrashItem) (string, error) {
	raw, err := d.trashRaw(it)
	if err != nil {
		return "", err
	}
	last, err := bp.Parse(raw)
	if err != nil {
		return "", err
	}
	doc, err := d.asNew(last)
	if err != nil {
		return "", err
	}
	p, err := d.Store.CreateIn(filepath.Join(d.Store.Dir(), store.PersonalDir), doc, strings.TrimSuffix(path.Base(it.Rel), ".md"))
	if err != nil {
		return "", err
	}
	r, err := d.release(p, relOpts{mode: modePublish, team: it.Team, note: "restored after it was deleted for the team"})
	if err != nil {
		if os.Remove(p) == nil {
			d.Store.Forget(p)
		}
		return "", err
	}
	return r.Path, nil
}

// asNew is a new document of the local user from the plan of doc, whose id
// is a deleted one's. Its review log begins again: entries are signed for
// the old id.
func (d *Node) asNew(doc *bp.Document) (*bp.Document, error) {
	doc, err := bp.Compose(doc, doc.EOL(), nil, nil)
	if err != nil {
		return nil, err
	}
	for _, k := range []string{bp.KeyTeam, bp.KeyVersion, bp.KeyArchived, bp.KeyImplemented, bp.KeyMovedTo} {
		doc.DeleteFrontmatter(k)
	}
	doc.SetFrontmatter(name.FrontmatterID, newUUID())
	doc.SetFrontmatter(name.FrontmatterOwner, addr.Canonical(d.self.Email))
	return doc.Reparse()
}

// deletedFor reports whether the document id was deleted for the team h,
// by a deletion that counts.
func (d *Node) deletedFor(h *held, id string) bool {
	raw, err := os.ReadFile(filepath.Join(tombDir(h), id+".md"))
	if err != nil {
		return false
	}
	stub, err := bp.Parse(raw)
	if err != nil || stub.KalkaID() != id {
		return false
	}
	head, ok := merge.Releases(entriesOf(stub), id, h.team()).Head()
	return ok && head.Release.Deleted
}

// --- whole folders ---

// restoreBelow writes every file kalka has a copy of below dir, "" for all
// of them. A file that is there stays as it is.
func (d *Node) restoreBelow(dir string) (docs int, left []string, err error) {
	set := d.keep.copies()
	if set == nil {
		return 0, nil, errors.New("there are no copies")
	}
	d.keep.looking.Lock()
	defer d.keep.looking.Unlock()
	root := d.Store.Dir()
	for _, rel := range slices.Sorted(maps.Keys(set.Files())) {
		if dir != "" && topOf(rel) != dir {
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		if st, err := os.Stat(p); err == nil && st.Size() > 0 {
			continue
		}
		raw, ok := set.Text(rel)
		if !ok {
			left = append(left, rel)
			continue
		}
		err := os.MkdirAll(filepath.Dir(p), 0o755)
		if err == nil {
			err = fsutil.WriteAtomic(p, raw, nil)
		}
		if err != nil {
			d.logf("restoring %s: %v", rel, err)
			left = append(left, rel)
			continue
		}
		if copies.IsDocument(rel) {
			docs++
		}
	}
	for _, t := range d.teamDirs() {
		_ = fsutil.Hide(filepath.Join(t.Dir, ".kalka"))
	}
	if dir != "" {
		d.keep.forgetAbsent(dir + "/")
	}
	_ = d.Store.Reopen(root)
	select {
	case d.keep.rewatch <- struct{}{}:
	default:
	}
	d.bus.Publish(BusEvent{Type: "teams"})
	d.bus.Publish(BusEvent{Type: "folder"})
	return docs, left, nil
}

// restoreFolder makes the blueprint folder again, with everything kalka
// has a copy of.
func (d *Node) restoreFolder() (docs int, left []string, err error) {
	root := d.keep.folder
	if err := os.MkdirAll(root, 0o755); err != nil {
		return 0, nil, err
	}
	docs, left, err = d.restoreBelow("")
	if err == nil {
		d.Look()
	}
	return docs, left, err
}

// Look compares the folder with the copies now: Try again.
func (d *Node) Look() { d.look() }

// UseFolder works with another blueprint folder from now on. Its copies
// are its own; those of the folder before stay their time.
func (d *Node) UseFolder(dir string) error {
	k := d.keep
	k.looking.Lock()
	defer k.looking.Unlock()
	if err := d.Store.Reopen(dir); err != nil {
		return err
	}
	_ = os.Mkdir(filepath.Join(dir, store.PersonalDir), 0o755)
	k.mu.Lock()
	k.folder, k.away, k.gone = dir, false, nil
	k.came = map[string]time.Time{}
	k.absent, k.resting, k.missing = map[string]time.Time{}, map[string]stamp{}, map[string][]MissingDoc{}
	if k.set != nil {
		k.set = copies.Open(k.root, dir, d.now())
	}
	k.mu.Unlock()
	select {
	case k.rewatch <- struct{}{}:
	default:
	}
	k.poke()
	d.logf("the blueprint folder is %s now", dir)
	for _, t := range []string{"status", "folder", "teams", "waiting"} {
		d.bus.Publish(BusEvent{Type: t})
	}
	d.kickTeam("")
	return nil
}

// --- earlier copies ---

// EarlierCopy is a text a document had before a change.
type EarlierCopy struct {
	// Date names it: when the text was replaced, in local time.
	Date  string    `json:"date"`
	At    time.Time `json:"at"`
	Until time.Time `json:"until,omitzero"`
}

// EarlierCopies are the earlier copies of one document.
type EarlierCopies struct {
	Path string `json:"path"`
	Rel  string `json:"rel"`
	// CanRestore: the local user may put one back.
	CanRestore bool          `json:"can_restore"`
	Copies     []EarlierCopy `json:"copies"`
}

func (d *Node) earlierOf(p string) (f *store.File, rel string, set *copies.Set, err error) {
	if f, err = d.Store.Load(d.resolve(p)); err != nil {
		return nil, "", nil, err
	}
	return f, filepath.ToSlash(d.rel(f.Path)), d.keep.copies(), nil
}

// EarlierCopies lists the earlier copies of the document at p, the newest
// first.
func (d *Node) EarlierCopies(p string) (EarlierCopies, error) {
	f, rel, set, err := d.earlierOf(p)
	if err != nil {
		return EarlierCopies{}, err
	}
	out := EarlierCopies{Path: f.Path, Rel: rel, CanRestore: d.ownsAt(f.Path, f.Doc), Copies: []EarlierCopy{}}
	if set == nil {
		return out, nil
	}
	for _, e := range set.EarlierOf(rel) {
		out.Copies = append(out.Copies, EarlierCopy{Date: e.Stamp, At: e.At, Until: d.until(set.Age(e.Since))})
	}
	return out, nil
}

// earlierText finds the copy that date names: its whole name, or a day
// with one copy.
func (d *Node) earlierText(p, date string) (f *store.File, raw []byte, err error) {
	f, rel, set, err := d.earlierOf(p)
	if err != nil {
		return nil, nil, err
	}
	var hit []string
	if set != nil {
		for _, e := range set.EarlierOf(rel) {
			if e.Stamp == date {
				hit = []string{e.Stamp}
				break
			}
			if strings.HasPrefix(e.Stamp, date) && date != "" {
				hit = append(hit, e.Stamp)
			}
		}
	}
	switch len(hit) {
	case 0:
		return f, nil, fmt.Errorf("there is no earlier copy of %s from %s", rel, date)
	case 1:
		raw, ok := set.EarlierText(rel, hit[0])
		if !ok {
			return f, nil, fmt.Errorf("the earlier copy of %s from %s cannot be read", rel, hit[0])
		}
		return f, raw, nil
	}
	return f, nil, fmt.Errorf("%s has several earlier copies from %s: say which of %s", rel, date, strings.Join(hit, ", "))
}

// EarlierText is the text of one earlier copy with the text there is now,
// both without the review log, to compare them.
type EarlierText struct {
	Text string `json:"text"`
	Now  string `json:"now"`
}

// EarlierText reads the earlier copy of the document at p that date names.
func (d *Node) EarlierText(p, date string) (EarlierText, error) {
	f, raw, err := d.earlierText(p, date)
	if err != nil {
		return EarlierText{}, err
	}
	plan := func(raw []byte) string {
		if doc, err := bp.Parse(raw); err == nil {
			if only, err := store.PlanOnly(doc); err == nil {
				// The heading of the log stays in a plan; here it says nothing.
				text := strings.TrimRight(string(only), "\r\n")
				return strings.TrimRight(strings.TrimSuffix(text, "## "+bp.LogTitle), "\r\n") + "\n"
			}
		}
		return string(raw)
	}
	return EarlierText{Text: plan(raw), Now: plan(f.Raw)}, nil
}

// EarlierRestore puts an earlier copy back into the document at p. The
// text there is now becomes an earlier copy itself.
func (d *Node) EarlierRestore(p, date string) (Restored, error) {
	f, raw, err := d.earlierText(p, date)
	if err != nil {
		return Restored{}, err
	}
	if !d.ownsAt(f.Path, f.Doc) {
		return Restored{}, &Error{Kind: KindNotOwner, Msg: fmt.Sprintf("only %s, the owner, can put an earlier text back into this document; you can read it and copy from it", f.Doc.Owner())}
	}
	if err := d.putText(f.Path, raw); err != nil {
		return Restored{}, err
	}
	return Restored{Path: f.Path, Rel: d.rel(f.Path), Title: f.Doc.Title(), What: "earlier"}, nil
}

// putText puts the plan of raw into the document at p, which keeps its
// kalka_ keys and its review log: in a team it is an unreleased edit then.
func (d *Node) putText(p string, raw []byte) error {
	text, err := bp.Parse(raw)
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		f, err := d.Store.Load(p)
		if err != nil {
			return err
		}
		doc, err := text.Reparse()
		if err != nil {
			return err
		}
		_, inTeam := d.teamDirAt(f.Path)
		now := f.Doc.Frontmatter().KalkaKeys()
		if inTeam || len(now) > 0 {
			keys := maps.Clone(now)
			maps.Copy(keys, doc.Frontmatter().KalkaKeys())
			doc.RestoreKeys(f.Doc, slices.Sorted(maps.Keys(keys)))
			if doc, err = doc.Reparse(); err != nil {
				return err
			}
		}
		lead, items := merge.Entries(f.Doc, text)
		if doc, err = bp.Compose(doc, f.Doc.EOL(), lead, items); err != nil {
			return err
		}
		if doc.PlanHash() == f.Doc.PlanHash() {
			return errors.New("the document has this text already")
		}
		if set := d.keep.copies(); set != nil {
			if err := errors.Join(set.KeepEarlier(filepath.ToSlash(d.rel(f.Path)), f.Raw, d.now()), set.Save()); err != nil {
				return err
			}
		}
		err = d.Store.Update(f, doc)
		if errors.Is(err, fsutil.ErrChanged) && attempt < 3 {
			continue
		}
		return err
	}
}
