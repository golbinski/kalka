package core

// The keeper (spec 14.2): it compares the blueprint folder with the copies
// kept outside of it, keeps what is new, and brings back what is a team's.
// The copies decide nothing: a document's state is computed from its file.

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/copies"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/store"
	"github.com/golbinski/kalka/internal/syncproto"
	"github.com/golbinski/kalka/internal/teamlog"
)

// How long the copies are kept (Keep copies for, spec 22.2), in days.
const (
	KeepDays    = 30
	KeepForever = -1
	KeepOff     = 0
)

// Timing of the keeper.
var (
	// MissingGrace is how long a file is missing before it counts as gone:
	// it may be renamed, moved, or in the middle of being saved.
	MissingGrace = 3 * time.Second
	// CopySettle is how long a file rests before its text is kept.
	CopySettle = time.Second
	// SweepEvery is the time between two looks when nothing is heard, and
	// FolderEvery that between two looks at the folder itself.
	SweepEvery  = time.Minute
	FolderEvery = 5 * time.Second
)

// stamp is a file as the last look saw it.
type stamp struct{ size, mod int64 }

func stampOf(st fs.FileInfo) stamp { return stamp{st.Size(), st.ModTime().UnixNano()} }

// GoneTeam is a team whose folder is gone, or was taken away as a whole.
type GoneTeam struct {
	Team string `json:"team"`
	Name string `json:"name"`
	// Dir is the folder's name in the blueprint folder.
	Dir   string    `json:"dir"`
	Since time.Time `json:"since"`
	Docs  int       `json:"docs"`
}

// MissingDoc is a team document that is not here and that kalka has no
// copy of: a teammate brings it back.
type MissingDoc struct {
	KalkaID string    `json:"kalka_id"`
	Title   string    `json:"title"`
	Since   time.Time `json:"since"`
}

type keeper struct {
	root   string // where the copies of every folder lie, "" for none
	folder string // the blueprint folder, as the settings name it

	// looking lets one look or restore run at a time. The lock of a
	// document is taken inside it, never outside.
	looking sync.Mutex

	mu      sync.Mutex // guards what follows
	set     *copies.Set
	days    int
	away    bool
	gone    []GoneTeam
	absent  map[string]time.Time // paths that are missing, since when (wall clock)
	came    map[string]time.Time // files that are new since the start (wall clock)
	resting map[string]stamp     // files that changed, as the last look saw them
	missing map[string][]MissingDoc
	fault   string
	wake    chan struct{}
	rewatch chan struct{}
}

func newKeeper(root, folder string, days int, now time.Time) *keeper {
	k := &keeper{root: root, folder: folder, days: days, absent: map[string]time.Time{}, came: map[string]time.Time{}, resting: map[string]stamp{},
		missing: map[string][]MissingDoc{}, wake: make(chan struct{}, 1), rewatch: make(chan struct{}, 1)}
	if root != "" && folder != "" && days != KeepOff {
		k.set = copies.Open(root, folder, now)
	}
	return k
}

func (k *keeper) copies() *copies.Set {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.set
}

func (k *keeper) keepDays() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.days
}

func (k *keeper) isAway() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.away
}

func (k *keeper) goneTeams() []GoneTeam {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.Clone(k.gone)
}

func (k *keeper) missingIn(team string) []MissingDoc {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.Clone(k.missing[team])
}

func (k *keeper) poke() {
	select {
	case k.wake <- struct{}{}:
	default:
	}
}

// failed keeps what went wrong with the copies, for the doctor and the
// page; nil when it works again.
func (d *Node) copiesFailed(err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	d.keep.mu.Lock()
	news := d.keep.fault != msg
	d.keep.fault = msg
	d.keep.mu.Unlock()
	if news {
		if err != nil {
			d.logf("the copies cannot be written: %v", err)
		}
		d.bus.Publish(BusEvent{Type: "status"})
	}
}

// SeeGone finds the teams whose folder is gone, for a view without a
// daemon: it writes nothing and does not wait.
func (d *Node) SeeGone() {
	set := d.keep.copies()
	if set == nil || d.keep.isAway() {
		return
	}
	disk := d.list()
	for dir, t := range keptTeams(set, set.Files()) {
		if _, held := d.teamByHash(t.Team); held || slices.ContainsFunc(slices.Collect(maps.Keys(disk.files)), func(rel string) bool { return topOf(rel) == dir }) {
			continue
		}
		t.Since = d.now().UTC()
		d.keep.gone = append(d.keep.gone, t)
	}
}

// folderIsAway says whether the blueprint folder is gone: it is not there,
// or it is empty although kalka knows files in it, as the place is where a
// drive is not connected.
func folderIsAway(dir string, set *copies.Set) bool {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	if set == nil || len(set.Files()) == 0 {
		return false
	}
	return !slices.ContainsFunc(ents, func(e os.DirEntry) bool { return !strings.HasPrefix(e.Name(), ".") })
}

// FolderGone is folderIsAway for who runs no kalka, with the number of
// documents that the copies in copiesDir can bring back.
func FolderGone(copiesDir, folder string) (gone bool, docs int) {
	set := copies.Open(copiesDir, folder, time.Now())
	return folderIsAway(folder, set), documentsIn(set)
}

// ownWrites tells the copies what kalka itself does.
type ownWrites struct{ d *Node }

func (o ownWrites) rel(p string) (string, bool) {
	r, err := filepath.Rel(o.d.Store.Dir(), p)
	return filepath.ToSlash(r), err == nil && !strings.HasPrefix(r, "..")
}

func (o ownWrites) Wrote(p string, raw []byte) {
	set := o.d.keep.copies()
	rel, ok := o.rel(p)
	if set == nil || !ok {
		return
	}
	var mod time.Time
	if st, err := os.Stat(p); err == nil {
		mod = st.ModTime()
	}
	o.d.copiesFailed(set.Keep(rel, raw, mod, o.d.now()))
	o.d.keep.poke()
}

func (o ownWrites) Moved(from, to string) {
	set := o.d.keep.copies()
	a, ok := o.rel(from)
	b, ok2 := o.rel(to)
	if set != nil && ok && ok2 {
		o.d.copiesFailed(set.Moved(a, b))
		o.d.keep.poke()
	}
}

func (o ownWrites) Removed(p string) {
	set := o.d.keep.copies()
	if rel, ok := o.rel(p); set != nil && ok {
		o.d.copiesFailed(set.Drop(rel))
		o.d.keep.poke()
	}
}

// keepLoop looks at the folder when something changed in it, and from time
// to time when nothing is heard.
func (d *Node) keepLoop(ctx context.Context) {
	folder, stop := d.Store.Subscribe()
	defer stop()
	poll := time.NewTicker(FolderEvery)
	defer poll.Stop()
	next := time.NewTimer(0)
	defer next.Stop()
	due := time.Now()
	set := func(after time.Duration) { due = time.Now().Add(after); next.Reset(after) }
	// Events only bring a look forward: a folder that is never quiet is
	// looked at too, and look itself waits for each file to rest.
	soon := func(after time.Duration) {
		if time.Until(due) > after {
			set(after)
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-folder:
			soon(CopySettle / 2)
		case <-d.keep.wake:
			soon(CopySettle / 2)
		case <-poll.C:
			if folderIsAway(d.keep.folder, d.keep.copies()) != d.keep.isAway() {
				soon(0)
			}
		case <-next.C:
			if d.look() {
				set(CopySettle)
			} else {
				set(SweepEvery)
			}
		}
	}
}

// watchFolder follows the folder, anew each time it is another one or is
// back.
func (d *Node) watchFolder(ctx context.Context) {
	for ctx.Err() == nil {
		wctx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); _ = d.Store.Watch(wctx) }()
		select {
		case <-ctx.Done():
		case <-d.keep.rewatch:
		}
		cancel()
		<-done
	}
}

// seeFolder brings the store in line with whether the folder is there, and
// reports whether it is.
func (d *Node) seeFolder() bool {
	k := d.keep
	away := folderIsAway(k.folder, k.copies())
	k.mu.Lock()
	was := k.away
	k.away = away
	k.mu.Unlock()
	switch {
	case away && !was:
		d.Store.SetAway()
		d.logf("the folder %s is not there: nothing is written until it is back", k.folder)
	case !away && was:
		if err := d.Store.Reopen(k.folder); err != nil {
			d.logf("the folder %s: %v", k.folder, err)
			d.Store.SetAway()
			k.mu.Lock()
			k.away = true
			k.mu.Unlock()
			return false
		}
		_ = os.Mkdir(filepath.Join(k.folder, store.PersonalDir), 0o755)
		d.logf("the folder %s is there again", k.folder)
		select {
		case k.rewatch <- struct{}{}:
		default:
		}
		d.kickTeam("")
	}
	if away != was {
		for _, t := range []string{"status", "folder", "teams", "waiting"} {
			d.bus.Publish(BusEvent{Type: t})
		}
	}
	return !away
}

// absentFor notes that rel is missing, and reports whether it has been for
// long enough to count.
func (k *keeper) absentFor(rel string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	t, ok := k.absent[rel]
	if !ok {
		t = time.Now()
		k.absent[rel] = t
	}
	return time.Since(t) >= MissingGrace
}

// cameSince reports whether the file at to is new since rel is missing.
func (k *keeper) cameSince(to, rel string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	came, ok := k.came[to]
	return ok && !came.Before(k.absent[rel])
}

// rested reports whether the file has not changed since the last look.
func (k *keeper) rested(rel string, st fs.FileInfo) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	was, ok := k.resting[rel]
	k.resting[rel] = stampOf(st)
	return ok && was == stampOf(st)
}

// techDirs are the folders under a team's .kalka/ that have copies: the
// released versions, which pins need, and the tombstones, without which a
// deleted document can come back.
var techDirs = []string{"snapshots", "tombstones"}

// listing is the folder as it is on the disk: the files that have copies,
// by path, and the folders under each team's .kalka/ that are there.
type listing struct {
	files map[string]fs.FileInfo
	tech  map[string]bool
}

func (d *Node) list() listing {
	root := d.Store.Dir()
	l := listing{files: map[string]fs.FileInfo{}, tech: map[string]bool{}}
	_ = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || p == root {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		tech := len(parts) > 1 && parts[1] == ".kalka"
		if e.IsDir() {
			switch {
			case tech && len(parts) == 3:
				if !slices.Contains(techDirs, parts[2]) {
					return filepath.SkipDir
				}
				l.tech[rel] = true
			case !tech && strings.HasPrefix(e.Name(), "."):
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(e.Name(), ".") || tech && len(parts) < 4 ||
			!tech && !strings.EqualFold(path.Ext(rel), ".md") && !(len(parts) == 2 && isTeamLog(rel)) {
			return nil
		}
		if st, err := e.Info(); err == nil && st.Mode().IsRegular() {
			l.files[rel] = st
		}
		return nil
	})
	return l
}

func isTeamLog(rel string) bool { return strings.HasSuffix(rel, "-team.log") }

func topOf(rel string) string {
	top, _, nested := strings.Cut(rel, "/")
	if !nested {
		return ""
	}
	return top
}

// did is what one look did, for one notice of each kind.
type did struct {
	trashed []copies.Trashed
	back    []string // titles of files put back
	backAt  string
	wrapped []string // titles of files that got their keys and review back
	wrapAt  string
}

// look compares the folder with the copies once. It reports whether to
// look again soon, as something has not settled yet.
func (d *Node) look() (again bool) {
	k := d.keep
	k.looking.Lock()
	defer k.looking.Unlock()
	if d.project != nil || !d.seeFolder() {
		return false
	}
	set := k.copies()
	if set == nil {
		return d.seeMissing()
	}
	now := d.now()
	set.Count(now)
	disk, had := d.list(), set.Files()
	k.settledOnly(disk, had)
	gone, again := d.seeTeams(set, disk, had)
	var done did
	if d.mendTech(set, disk, had, gone) {
		again = true
		disk = d.list()
	}
	if d.seeAbsent(set, disk, had, gone, now, &done) {
		again = true
	}
	if d.seeChanged(set, disk, gone, now) {
		again = true
	}
	if d.seeMissing() {
		again = true
	}
	d.expire(set)
	if err := set.Save(); err != nil {
		d.copiesFailed(err)
	}
	d.sayWhatLookDid(done)
	return again
}

// settledOnly forgets what is not missing or changing any more.
func (k *keeper) settledOnly(disk listing, had map[string]copies.File) {
	k.mu.Lock()
	defer k.mu.Unlock()
	maps.DeleteFunc(k.absent, func(rel string, _ time.Time) bool {
		_, kept := had[rel]
		return !strings.HasPrefix(rel, "\x00") && (!kept || disk.files[rel] != nil && disk.files[rel].Size() > 0)
	})
	maps.DeleteFunc(k.resting, func(rel string, _ stamp) bool {
		st := disk.files[rel]
		f, kept := had[rel]
		return st == nil || kept && f.Same(st)
	})
}

// keptTeams are the teams the copies hold, by folder.
func keptTeams(set *copies.Set, had map[string]copies.File) map[string]GoneTeam {
	out := map[string]GoneTeam{}
	for rel := range had {
		if !isTeamLog(rel) {
			continue
		}
		raw, ok := set.Text(rel)
		if !ok {
			continue
		}
		for _, o := range teamlog.Parse(raw) {
			if o.Kind == teamlog.CreateTeam && o.Team == "" && teamlog.LogName(o.Args.Name) == path.Base(rel) {
				t := GoneTeam{Team: o.Hash(), Name: o.Args.Name, Dir: topOf(rel)}
				for r := range had {
					if topOf(r) == t.Dir && copies.IsDocument(r) {
						t.Docs++
					}
				}
				out[t.Dir] = t
				break
			}
		}
	}
	return out
}

// seeTeams finds the teams whose whole folder is gone. Somebody may want to
// be rid of the team, so nothing of it is put back before they say so.
func (d *Node) seeTeams(set *copies.Set, disk listing, had map[string]copies.File) (gone map[string]bool, again bool) {
	gone = map[string]bool{}
	var out []GoneTeam
	kept := keptTeams(set, had)
	present := map[string]bool{}
	for rel := range disk.files {
		present[topOf(rel)] = true
	}
	for dir, t := range kept {
		if present[dir] {
			continue
		}
		if now, ok := d.teamByHash(t.Team); ok { // its folder has another name now
			to := filepath.Base(now.Dir)
			for rel := range had {
				if topOf(rel) == dir {
					d.copiesFailed(set.Moved(rel, to+strings.TrimPrefix(rel, dir)))
				}
			}
			again = true
			continue
		}
		// Named at once, so that nothing takes its name; a renamed folder
		// takes it back at the next look.
		gone[dir] = true
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b GoneTeam) int { return cmp.Compare(a.Name, b.Name) })
	k := d.keep
	k.mu.Lock()
	for i := range out {
		out[i].Since = d.now().UTC()
		for _, o := range k.gone {
			if o.Team == out[i].Team {
				out[i].Since = o.Since
			}
		}
	}
	news := !slices.Equal(out, k.gone)
	k.gone = out
	k.mu.Unlock()
	if news {
		for _, t := range out {
			d.logf("the folder of team %s is gone: kalka asks before it brings it back", t.Name)
		}
		d.bus.Publish(BusEvent{Type: "teams"})
		d.bus.Publish(BusEvent{Type: "waiting"})
	}
	return gone, again
}

func (k *keeper) forgetAbsent(rel string) {
	k.mu.Lock()
	delete(k.absent, rel)
	k.mu.Unlock()
}

// mendTech puts back a team log that is gone or shorter, and the folders
// under .kalka/ that are gone, and keeps what is new in them. Only the log
// of kalka says so. It reports whether it wrote or waits.
func (d *Node) mendTech(set *copies.Set, disk listing, had map[string]copies.File, gone map[string]bool) (again bool) {
	root := d.Store.Dir()
	for _, rel := range slices.Sorted(maps.Keys(had)) {
		if gone[topOf(rel)] || copies.IsDocument(rel) {
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		if isTeamLog(rel) {
			raw, ok := set.Text(rel)
			if st := disk.files[rel]; !ok || st != nil && had[rel].Same(st) {
				continue
			}
			if disk.files[rel] == nil && !d.keep.absentFor(rel) {
				again = true
				continue
			}
			before, _, _ := teamlog.ReadFile(p)
			after, err := teamlog.AppendFile(p, teamlog.Parse(raw))
			if err != nil {
				d.logf("putting back %s: %v", rel, err)
			} else if len(after) > len(before) {
				d.logf("%s had lost operations; kalka put them back", rel)
				d.bus.Publish(BusEvent{Type: "teams"})
				again = true
			}
			continue
		}
		if disk.files[rel] != nil {
			continue
		}
		parts := strings.Split(rel, "/")
		if disk.tech[strings.Join(parts[:3], "/")] {
			d.copiesFailed(set.Drop(rel)) // kalka removed this one
			continue
		}
		if !d.keep.absentFor(rel) {
			again = true
			continue
		}
		raw, ok := set.Text(rel)
		if !ok {
			continue
		}
		err := os.MkdirAll(filepath.Dir(p), 0o755)
		if err == nil {
			_ = fsutil.Hide(filepath.Join(root, parts[0], parts[1]))
			err = fsutil.WriteAtomic(p, raw, nil)
		}
		if err != nil {
			d.logf("putting back %s: %v", rel, err)
			continue
		}
		d.logf("put back %s", rel)
		again = true
	}
	for rel, st := range d.list().files {
		if copies.IsDocument(rel) || gone[topOf(rel)] {
			continue
		}
		if f, ok := had[rel]; ok && f.Same(st) {
			continue
		}
		if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			d.copiesFailed(set.Keep(rel, raw, st.ModTime(), d.now()))
		}
	}
	return again
}

// seeAbsent takes up the documents that had a text and have no file, or an
// empty one: a renamed file keeps its copies, a team document is put back,
// and any other goes to the trash.
func (d *Node) seeAbsent(set *copies.Set, disk listing, had map[string]copies.File, gone map[string]bool, now time.Time, done *did) (again bool) {
	root := d.Store.Dir()
	teams := map[string]bool{}
	for rel := range had {
		if isTeamLog(rel) {
			teams[topOf(rel)] = true
		}
	}
	for _, rel := range slices.Sorted(maps.Keys(had)) {
		st := disk.files[rel]
		if gone[topOf(rel)] || !copies.IsDocument(rel) || st != nil && st.Size() > 0 {
			continue
		}
		if !d.keep.absentFor(rel) {
			again = true
			continue
		}
		if _, here := d.teamDirAt(filepath.Join(root, filepath.FromSlash(rel))); !here && teams[topOf(rel)] {
			again = true // its team log comes back first
			continue
		}
		raw, ok := set.Text(rel)
		if !ok {
			d.copiesFailed(set.Drop(rel))
			continue
		}
		kept, err := bp.Parse(raw)
		if err == nil {
			p := filepath.Join(root, filepath.FromSlash(rel))
			if h, err := d.heldAt(p); err == nil && isTeamDoc(h, p, kept, false) == "" {
				if at, what := d.mend(h, rel, raw); what == mendedBack {
					done.back, done.backAt = append(done.back, kept.Title()), at
				}
				continue
			}
		}
		if st != nil {
			d.copiesFailed(set.Keep(rel, nil, st.ModTime(), now)) // an emptied draft has an earlier copy
			continue
		}
		if to := d.renamed(set, disk, rel, had[rel], raw); to != "" {
			d.copiesFailed(set.Moved(rel, to))
			again = true
			continue
		}
		t, err := set.ToTrash(rel, now)
		if err != nil {
			d.copiesFailed(err)
			continue
		}
		done.trashed = append(done.trashed, t)
	}
	return again
}

// renamed finds the file that a document moved to: one that came while the
// document was missing, with the same kalka_id, or with the same text.
func (d *Node) renamed(set *copies.Set, disk listing, rel string, f copies.File, raw []byte) string {
	known := set.Files()
	for _, to := range slices.Sorted(maps.Keys(disk.files)) {
		if to == rel || !copies.IsDocument(to) || f.KalkaID == "" && disk.files[to].Size() != f.Size {
			continue
		}
		if k, ok := known[to]; ok && k.Hash != f.Hash && !d.keep.cameSince(to, rel) {
			continue
		}
		cur, err := os.ReadFile(filepath.Join(d.Store.Dir(), filepath.FromSlash(to)))
		if err != nil {
			continue
		}
		if f.KalkaID == "" {
			if bytes.Equal(cur, raw) {
				return to
			}
			continue
		}
		if doc, err := bp.Parse(cur); err == nil && doc.KalkaID() == f.KalkaID {
			return to
		}
	}
	return ""
}

// seeChanged keeps the texts that are new or changed and have rested.
func (d *Node) seeChanged(set *copies.Set, disk listing, gone map[string]bool, now time.Time) (again bool) {
	had := set.Files()
	root := d.Store.Dir()
	var fault error
	for _, rel := range slices.Sorted(maps.Keys(disk.files)) {
		st := disk.files[rel]
		f, known := had[rel]
		if !copies.IsDocument(rel) || gone[topOf(rel)] || st.Size() == 0 || st.Size() > bp.MaxFile || known && f.Same(st) {
			continue
		}
		if !d.keep.rested(rel, st) && !oldEnough(st, now) {
			again = true
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if known && f.KalkaID != "" {
			if kept, ok := set.Text(rel); ok {
				if h, err := d.heldAt(p); err == nil {
					if doc, err := bp.Parse(kept); err == nil && isTeamDoc(h, p, doc, false) == "" {
						if _, what := d.mend(h, rel, kept); what != mendedNothing {
							if what == mendedWrap {
								d.sayWrapped(doc.Title(), p, h)
							}
							continue // kalka wrote the file, and the copies know
						}
						if cur, err := bp.Parse(raw); err != nil || cur.Blocked() && len(entriesOf(cur)) < len(entriesOf(doc)) {
							// Its review log cannot go round this text yet. So
							// the last text stays the one that has it.
							d.copiesFailed(set.KeepEarlier(rel, raw, now))
							continue
						}
					}
				}
			}
		}
		if !known {
			d.keep.mu.Lock()
			d.keep.came[rel] = time.Now()
			d.keep.mu.Unlock()
		}
		if err := set.Keep(rel, raw, st.ModTime(), now); err != nil {
			fault = err
		}
	}
	d.copiesFailed(fault)
	return again
}

// oldEnough: a file written long ago is not in the middle of being saved.
func oldEnough(st fs.FileInfo, now time.Time) bool {
	return now.Sub(st.ModTime()) > 10*CopySettle && time.Since(st.ModTime()) > 10*CopySettle
}

// seeMissing finds the documents of a team that are not here although
// their released versions are, and that kalka cannot put back itself.
func (d *Node) seeMissing() (again bool) {
	k := d.keep
	ids := map[string]map[string]bool{}
	for _, in := range d.Store.List() {
		if in.KalkaID != "" {
			if ids[in.Scope] == nil {
				ids[in.Scope] = map[string]bool{}
			}
			ids[in.Scope][in.KalkaID] = true
		}
	}
	all := map[string][]MissingDoc{}
	var fresh []Notice
	for _, t := range d.teamDirs() {
		h := &held{dir: t}
		sn := d.snaps(h)
		for _, id := range sn.IDs() {
			id = strings.ToLower(id)
			mark := "\x00" + t.Team + "/" + id
			if _, err := os.Stat(filepath.Join(tombDir(h), id+".md")); err == nil || ids[filepath.Base(t.Dir)][id] {
				k.forgetAbsent(mark)
				continue
			}
			if !k.absentFor(mark) {
				again = true
				continue
			}
			m := MissingDoc{KalkaID: id, Title: id, Since: d.now().UTC()}
			if vs := sn.Versions(id); len(vs) > 0 {
				if raw, ok := sn.Get(id, vs[len(vs)-1]); ok {
					if doc, err := bp.Parse(raw); err == nil && doc.Title() != "" {
						m.Title = doc.Title()
					}
				}
			}
			k.mu.Lock()
			i := slices.IndexFunc(k.missing[t.Team], func(o MissingDoc) bool { return o.KalkaID == id })
			if i >= 0 {
				m.Since = k.missing[t.Team][i].Since
			}
			k.mu.Unlock()
			if i < 0 {
				fresh = append(fresh, Notice{Kind: NoticeMissing, Title: m.Title, Team: t.Name,
					Message: fmt.Sprintf("“%s” is missing from the folder of %s since %s. It comes back from a teammate's kalka", m.Title, t.Name, m.Since.Local().Format("15:04"))})
			}
			all[t.Team] = append(all[t.Team], m)
		}
	}
	k.mu.Lock()
	news := !maps.EqualFunc(all, k.missing, slices.Equal[[]MissingDoc])
	k.missing = all
	k.mu.Unlock()
	if news {
		d.bus.Publish(BusEvent{Type: "teams"})
	}
	if n := len(fresh); n > 1 {
		d.notice(Notice{Kind: NoticeMissing, Title: "Documents are missing", Team: fresh[0].Team,
			Message: fmt.Sprintf("%d documents are missing from the folder of %s. They come back from a teammate's kalka", n, fresh[0].Team)})
	} else if n == 1 {
		d.notice(fresh[0])
	}
	return again
}

// sayWhatLookDid makes one notice of each kind, however many files it is
// about.
func (d *Node) sayWhatLookDid(done did) {
	if n := len(done.trashed); n > 0 {
		ids := make([]string, n)
		for i, t := range done.trashed {
			ids[i] = t.ID
		}
		n1 := Notice{Kind: NoticeTrashed, Title: titleOf(done.trashed[0]), Trash: ids,
			Message: fmt.Sprintf("“%s” was deleted. It is in the Trash %s", titleOf(done.trashed[0]), d.keptFor())}
		if n > 1 {
			n1.Title, n1.Message = "Deleted", fmt.Sprintf("%d documents were deleted. They are in the Trash %s", n, d.keptFor())
		}
		d.notice(n1)
		d.bus.Publish(BusEvent{Type: "trash"})
	}
	if n := len(done.back); n > 0 {
		n1 := Notice{Kind: NoticePutBack, Title: done.back[0], Path: done.backAt,
			Message: fmt.Sprintf("“%s” was deleted from the folder, and kalka put it back. To delete it, choose Delete for the team", done.back[0])}
		if n > 1 {
			n1.Title, n1.Path = "Put back", ""
			n1.Message = fmt.Sprintf("%d team documents were deleted from the folder, and kalka put them back. To delete one, choose Delete for the team in the document", n)
		}
		d.notice(n1)
		d.bus.Publish(BusEvent{Type: "folder"})
	}
}

func titleOf(t copies.Trashed) string { return cmp.Or(t.Title, path.Base(t.Rel)) }

// keptFor says how long a deleted text is kept, as the end of a sentence.
func (d *Node) keptFor() string {
	switch n := d.keep.keepDays(); n {
	case KeepForever:
		return "until you delete it for good"
	case 1:
		return "for 1 day"
	default:
		return fmt.Sprintf("for %d days", n)
	}
}

func (d *Node) sayWrapped(title, p string, h *held) {
	d.notice(Notice{Kind: NoticeWrapped, Title: title, Path: p, Team: h.dir.Name,
		Message: fmt.Sprintf("“%s” was overwritten without its keys and its review. kalka put them back round the new text, which is an unreleased edit now. The text from before is in Earlier copies", title)})
}

// expire removes the copies that are past their days, those of other
// folders too, and what lies in the teams' own trash as long.
func (d *Node) expire(set *copies.Set) {
	days := d.keep.keepDays()
	if err := set.Expire(days); err != nil {
		d.copiesFailed(err)
	}
	known := map[string]bool{}
	for _, t := range d.teamTrash() {
		known[t.mark] = true
		if copies.Past(set.Mark(t.mark), days) {
			if err := os.Remove(t.file); err != nil {
				d.logf("removing %s: %v", t.file, err)
			}
		}
	}
	set.Unmark(func(n string) bool { return known[n] })
}

// expireOthers counts the days of the folders kalka worked with before.
func (d *Node) expireOthers() {
	set := d.keep.copies()
	if set == nil {
		return
	}
	for _, o := range copies.Every(d.keep.root, set.Dir(), d.now()) {
		o.Count(d.now())
		if err := errors.Join(o.Expire(d.keep.keepDays()), o.Save()); err != nil {
			d.logf("the copies in %s: %v", o.Dir(), err)
		}
	}
}

// SetKeepCopies sets how many days copies are kept, KeepForever or
// KeepOff. Off removes every copy there is; a shorter time removes those
// that are past it.
func (d *Node) SetKeepCopies(days int) error {
	k := d.keep
	if k.root == "" || k.keepDays() == days {
		return nil
	}
	k.looking.Lock()
	defer k.looking.Unlock()
	k.mu.Lock()
	set := k.set
	k.days = days
	if days == KeepOff {
		k.set, k.gone = nil, nil
	} else if set == nil {
		k.set = copies.Open(k.root, k.folder, d.now())
	}
	k.mu.Unlock()
	var err error
	if days == KeepOff {
		for _, o := range append(copies.Every(k.root, "", d.now()), set) {
			if o != nil {
				err = errors.Join(err, o.Clear())
			}
		}
	} else if set != nil {
		d.expire(set)
		err = set.Save()
	}
	d.bus.Publish(BusEvent{Type: "trash"})
	d.bus.Publish(BusEvent{Type: "teams"})
	k.poke()
	return err
}

// CopiesOver is how many copies a change of the setting to days removes.
func (d *Node) CopiesOver(days int) int {
	set := d.keep.copies()
	if set == nil {
		return 0
	}
	if days == KeepOff {
		n := set.All()
		for _, o := range copies.Every(d.keep.root, set.Dir(), d.now()) {
			n += o.All()
		}
		return n
	}
	n := set.Older(days)
	for _, t := range d.teamTrash() {
		if copies.Past(set.Mark(t.mark), days) {
			n++
		}
	}
	return n
}

// lockDoc takes the lock of a document for the keeper.
func (d *Node) lockDoc(id string) (func(), bool) { return d.Store.Lock(id, syncproto.LockWait) }
