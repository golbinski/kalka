// Package copies keeps the texts of a blueprint folder outside of it
// (spec 14.2), so that a file deleted or overwritten by mistake can be had
// again. It knows files and days, and nothing of teams: no state of a
// document is computed from a copy.
//
// The files are plain and lie as they lie in the blueprint folder, because
// somebody whose kalka does not start must find a text here by hand:
//
//	<folder>-<hash>/
//	  index.json                             what is known about the files
//	  now/personal/hold-notices.md           the last text
//	  earlier/personal/hold-notices/2026-12-26T0915.md   the text replaced then
//	  trash/personal/hold-notices.3fa9c1.md  a text whose file is gone
package copies

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/store"
)

const (
	indexFile  = "index.json"
	nowDir     = "now"
	earlierDir = "earlier"
	trashDir   = "trash"
)

// Stamp names an earlier copy: when its text was replaced, in local time.
const Stamp = "2006-01-02T1504"

const day = int64(24 * 60 * 60)

// File is the last text of one file of the folder.
type File struct {
	KalkaID string `json:"kalka_id,omitempty"`
	Title   string `json:"title,omitempty"`
	Hash    string `json:"hash"`
	Size    int64  `json:"size"`
	Mod     int64  `json:"mod"`
	// Day is the last day an earlier copy was made of it.
	Day string `json:"day,omitempty"`
}

// Earlier is a text a file had before a change.
type Earlier struct {
	// Stamp names it: when the text was replaced.
	Stamp string    `json:"stamp"`
	At    time.Time `json:"at"`
	Since int64     `json:"since"`
}

// Trashed is the last text of a file that is gone.
type Trashed struct {
	ID      string    `json:"id"`
	Rel     string    `json:"rel"`
	KalkaID string    `json:"kalka_id,omitempty"`
	Title   string    `json:"title,omitempty"`
	At      time.Time `json:"at"`
	Since   int64     `json:"since"`
}

type index struct {
	Folder string `json:"folder"`
	// Last is when the days were last counted, Seen the seconds counted.
	Last    time.Time            `json:"last"`
	Seen    int64                `json:"seen"`
	Files   map[string]*File     `json:"files"`
	Earlier map[string][]Earlier `json:"earlier,omitempty"`
	Trash   []Trashed            `json:"trash,omitempty"`
	// Marks say since when a file elsewhere, such as in a team's own
	// trash, is counted.
	Marks map[string]int64 `json:"marks,omitempty"`
}

// Set is the copies of one blueprint folder. Nothing is written before the
// first text is kept.
type Set struct {
	dir string

	mu    sync.Mutex
	ix    index
	dirty bool
}

// DirOf is where root holds the copies of folder: the folder's name, and a
// hash, since two folders can have the same name.
func DirOf(root, folder string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(folder)))
	return filepath.Join(root, store.SafeName(filepath.Base(folder))+"-"+hex.EncodeToString(sum[:4]))
}

// Open reads the copies root holds of folder.
func Open(root, folder string, now time.Time) *Set {
	return openAt(DirOf(root, folder), folder, now)
}

func openAt(dir, folder string, now time.Time) *Set {
	s := &Set{dir: dir}
	raw, err := os.ReadFile(filepath.Join(dir, indexFile))
	if err != nil || json.Unmarshal(raw, &s.ix) != nil {
		s.ix = index{}
		if folder != "" {
			s.rebuild(now)
		}
	}
	if folder != "" {
		s.ix.Folder = folder
	}
	if s.ix.Files == nil {
		s.ix.Files = map[string]*File{}
	}
	if s.ix.Earlier == nil {
		s.ix.Earlier = map[string][]Earlier{}
	}
	if s.ix.Marks == nil {
		s.ix.Marks = map[string]int64{}
	}
	return s
}

var trashName = regexp.MustCompile(`^(.*)\.([0-9a-f]{6})\.md$`)

// rebuild makes the index from the files, when it is lost or damaged. The
// days begin again.
func (s *Set) rebuild(now time.Time) {
	s.ix = index{Files: map[string]*File{}, Earlier: map[string][]Earlier{}, Marks: map[string]int64{}}
	walk := func(sub string, f func(rel, p string)) {
		root := filepath.Join(s.dir, sub)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if rel, err := filepath.Rel(root, p); err == nil {
					f(filepath.ToSlash(rel), p)
				}
			}
			return nil
		})
	}
	walk(nowDir, func(rel, p string) {
		if raw, err := os.ReadFile(p); err == nil {
			t := read(raw)
			s.ix.Files[rel] = &File{KalkaID: t.id, Title: t.title, Hash: hashOf(raw), Size: int64(len(raw))}
			s.dirty = true
		}
	})
	walk(earlierDir, func(rel, _ string) {
		at := now
		stamp := strings.TrimSuffix(path.Base(rel), ".md")
		if t, err := time.ParseInLocation(Stamp, stamp[:min(len(stamp), len(Stamp))], time.Local); err == nil {
			at = t
		}
		of := path.Dir(rel) + ".md"
		s.ix.Earlier[of] = append(s.ix.Earlier[of], Earlier{Stamp: stamp, At: at})
	})
	walk(trashDir, func(rel, p string) {
		m := trashName.FindStringSubmatch(path.Base(rel))
		raw, err := os.ReadFile(p)
		if m == nil || err != nil {
			return
		}
		t := read(raw)
		s.ix.Trash = append(s.ix.Trash, Trashed{ID: m[2], Rel: path.Join(path.Dir(rel), m[1]+".md"), KalkaID: t.id, Title: t.title, At: now})
	})
}

// Dir is where the copies lie.
func (s *Set) Dir() string { return s.dir }

func (s *Set) file(sub, rel string) string { return filepath.Join(s.dir, sub, filepath.FromSlash(rel)) }

func (s *Set) earlierFile(rel, stamp string) string {
	return s.file(earlierDir, strings.TrimSuffix(rel, ".md")+"/"+stamp+".md")
}

func (s *Set) trashFile(t Trashed) string {
	return s.file(trashDir, strings.TrimSuffix(t.Rel, ".md")+"."+t.ID+".md")
}

func hashOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// text is what a change is judged by.
type text struct {
	id, title string
	plan      string // the document without its review log
	keys      int
	entries   int
}

func read(raw []byte) text {
	doc, err := bp.Parse(raw)
	if err != nil {
		return text{plan: string(raw)}
	}
	t := text{id: doc.KalkaID(), title: doc.Title(), keys: len(doc.Frontmatter().KalkaKeys())}
	for _, it := range doc.Items() {
		if it.Entry != nil {
			t.entries++
		}
	}
	if plan, err := store.PlanOnly(doc); err == nil {
		t.plan = string(plan)
	} else {
		t.plan = string(raw)
	}
	return t
}

// accident says whether next looks as if it had replaced prev by mistake.
func accident(prev, next text) bool {
	return len(next.plan)*2 < len(prev.plan) || prev.keys > 0 && next.keys == 0 || prev.entries > 0 && next.entries == 0
}

// IsDocument says whether rel is a document, which has earlier copies; the
// team logs and what lies under .kalka have only their last text.
func IsDocument(rel string) bool {
	if !strings.EqualFold(path.Ext(rel), ".md") {
		return false
	}
	return !slices.ContainsFunc(strings.Split(rel, "/"), func(p string) bool { return strings.HasPrefix(p, ".") })
}

// Keep makes raw the last text of rel. Before the first change on a day,
// and before one that looks like an accident, the text from before becomes
// an earlier copy.
func (s *Set) Keep(rel string, raw []byte, mod, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, old := hashOf(raw), s.ix.Files[rel]
	if old != nil && old.Hash == hash {
		if old.Mod != mod.UnixNano() {
			old.Mod, s.dirty = mod.UnixNano(), true
		}
		return nil
	}
	next := read(raw)
	f := &File{KalkaID: next.id, Title: next.title, Hash: hash, Size: int64(len(raw)), Mod: mod.UnixNano()}
	if old != nil {
		f.Day = old.Day
		if prev, err := os.ReadFile(s.file(nowDir, rel)); err == nil && IsDocument(rel) {
			was, today := read(prev), now.Local().Format(time.DateOnly)
			bad := accident(was, next)
			if strings.TrimSpace(was.plan) != "" && (bad || was.plan != next.plan && old.Day != today) {
				if err := s.addEarlier(rel, prev, now); err != nil {
					return err // the last text stays, since it is nowhere else
				}
				f.Day = today
			}
		}
	}
	if err := fsutil.WritePrivate(s.file(nowDir, rel), raw); err != nil {
		return err
	}
	s.ix.Files[rel], s.dirty = f, true
	return nil
}

// KeepEarlier makes raw an earlier copy of rel, whatever day it is: the
// text that a restored one takes the place of.
func (s *Set) KeepEarlier(rel string, raw []byte, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.addEarlier(rel, raw, now); err != nil {
		return err
	}
	if f := s.ix.Files[rel]; f != nil {
		f.Day = now.Local().Format(time.DateOnly)
	}
	return nil
}

func (s *Set) addEarlier(rel string, raw []byte, now time.Time) error {
	have := s.ix.Earlier[rel]
	if n := len(have); n > 0 {
		if last, err := os.ReadFile(s.earlierFile(rel, have[n-1].Stamp)); err == nil && string(last) == string(raw) {
			return nil
		}
	}
	base := now.Local().Format(Stamp)
	stamp := base
	for i := 2; slices.ContainsFunc(have, func(e Earlier) bool { return e.Stamp == stamp }); i++ {
		stamp = fmt.Sprintf("%s-%d", base, i)
	}
	if err := fsutil.WritePrivate(s.earlierFile(rel, stamp), raw); err != nil {
		return err
	}
	s.ix.Earlier[rel], s.dirty = append(have, Earlier{Stamp: stamp, At: now.UTC(), Since: s.ix.Seen}), true
	return nil
}

// Files are the last texts, by path in the folder.
func (s *Set) Files() map[string]File {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]File, len(s.ix.Files))
	for rel, f := range s.ix.Files {
		out[rel] = *f
	}
	return out
}

// Same says whether the file at rel still has the size and time it had
// when its text was kept.
func (f File) Same(st fs.FileInfo) bool {
	return f.Size == st.Size() && f.Mod == st.ModTime().UnixNano()
}

// Text is the last text of rel.
func (s *Set) Text(rel string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ix.Files[rel] == nil {
		return nil, false
	}
	raw, err := os.ReadFile(s.file(nowDir, rel))
	return raw, err == nil
}

// Moved makes the copies of from those of to: the file has another name.
func (s *Set) Moved(from, to string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.ix.Files[from]
	if f == nil || from == to {
		return nil
	}
	if s.ix.Files[to] != nil { // the text there is newer
		if err := s.remove(s.file(nowDir, from)); err != nil {
			return err
		}
	} else {
		if err := s.rename(s.file(nowDir, from), s.file(nowDir, to)); err != nil {
			return err
		}
		s.ix.Files[to] = f
	}
	delete(s.ix.Files, from)
	s.dirty = true
	var left []Earlier
	for _, e := range s.ix.Earlier[from] {
		if !slices.ContainsFunc(s.ix.Earlier[to], func(o Earlier) bool { return o.Stamp == e.Stamp }) && s.rename(s.earlierFile(from, e.Stamp), s.earlierFile(to, e.Stamp)) == nil {
			s.ix.Earlier[to] = append(s.ix.Earlier[to], e)
		} else {
			left = append(left, e)
		}
	}
	s.setEarlier(from, left)
	slices.SortStableFunc(s.ix.Earlier[to], func(a, b Earlier) int { return a.At.Compare(b.At) })
	return nil
}

func (s *Set) setEarlier(rel string, es []Earlier) {
	s.dirty = true
	if len(es) == 0 {
		delete(s.ix.Earlier, rel)
		return
	}
	s.ix.Earlier[rel] = es
}

func (s *Set) rename(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	s.prune(from)
	return nil
}

// Drop forgets the last text of rel: kalka took the file away itself, or
// somebody chose to be rid of it. Its earlier copies stay their time.
func (s *Set) Drop(rel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ix.Files[rel] == nil {
		return nil
	}
	if err := s.remove(s.file(nowDir, rel)); err != nil {
		return err
	}
	delete(s.ix.Files, rel)
	s.dirty = true
	return nil
}

// DropBelow forgets every copy of the files below dir: somebody chose to be
// rid of them.
func (s *Set) DropBelow(dir string) error {
	below := func(rel string) bool { return strings.HasPrefix(rel, dir+"/") }
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dirty = true
	for rel := range s.ix.Files {
		if below(rel) {
			delete(s.ix.Files, rel)
		}
	}
	for rel := range s.ix.Earlier {
		if below(rel) {
			delete(s.ix.Earlier, rel)
		}
	}
	s.ix.Trash = slices.DeleteFunc(s.ix.Trash, func(t Trashed) bool { return below(t.Rel) })
	return errors.Join(os.RemoveAll(s.file(nowDir, dir)), os.RemoveAll(s.file(earlierDir, dir)), os.RemoveAll(s.file(trashDir, dir)))
}

func (s *Set) remove(p string) error {
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	s.prune(p)
	return nil
}

// prune removes the folders above p that are empty now.
func (s *Set) prune(p string) {
	for d := filepath.Dir(p); d != s.dir && len(d) > len(s.dir) && os.Remove(d) == nil; d = filepath.Dir(d) {
	}
}

// ToTrash moves the last text of rel to the trash: its file is gone.
func (s *Set) ToTrash(rel string, now time.Time) (Trashed, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.ix.Files[rel]
	if f == nil {
		return Trashed{}, fs.ErrNotExist
	}
	t := Trashed{Rel: rel, KalkaID: f.KalkaID, Title: f.Title, At: now.UTC(), Since: s.ix.Seen}
	for i := 0; ; i++ {
		t.ID = ShortID(rel, now.UTC().Format(time.RFC3339Nano), fmt.Sprint(i))
		if !slices.ContainsFunc(s.ix.Trash, func(o Trashed) bool { return o.ID == t.ID }) {
			break
		}
	}
	if err := s.rename(s.file(nowDir, rel), s.trashFile(t)); err != nil {
		return Trashed{}, err
	}
	delete(s.ix.Files, rel)
	s.ix.Trash, s.dirty = append(s.ix.Trash, t), true
	return t, nil
}

// ShortID is a name for a thing in the trash, short enough to type.
func ShortID(parts ...string) string {
	return hashOf([]byte(strings.Join(parts, "\x00")))[:6]
}

// Trash lists the texts whose files are gone, the latest first.
func (s *Set) Trash() []Trashed {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.ix.Trash)
	slices.Reverse(out)
	return out
}

// TrashText is the text of one of them.
func (s *Set) TrashText(id string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.ix.Trash {
		if t.ID == id {
			raw, err := os.ReadFile(s.trashFile(t))
			return raw, err == nil
		}
	}
	return nil, false
}

// DropTrash removes one from the trash.
func (s *Set) DropTrash(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.ix.Trash {
		if t.ID == id {
			if err := s.remove(s.trashFile(t)); err != nil {
				return err
			}
			s.ix.Trash, s.dirty = slices.Delete(s.ix.Trash, i, i+1), true
			return nil
		}
	}
	return fs.ErrNotExist
}

// EarlierOf lists the earlier copies of rel, the newest first.
func (s *Set) EarlierOf(rel string) []Earlier {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.ix.Earlier[rel])
	slices.Reverse(out)
	return out
}

// EarlierText is the text of one earlier copy.
func (s *Set) EarlierText(rel, stamp string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.ContainsFunc(s.ix.Earlier[rel], func(e Earlier) bool { return e.Stamp == stamp }) {
		return nil, false
	}
	raw, err := os.ReadFile(s.earlierFile(rel, stamp))
	return raw, err == nil
}

// Texts are all texts kept of the document kalkaID, for the review entries
// they hold.
func (s *Set) Texts(kalkaID string) [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out [][]byte
	add := func(p string) {
		if raw, err := os.ReadFile(p); err == nil && read(raw).id == kalkaID {
			out = append(out, raw)
		}
	}
	for rel, f := range s.ix.Files {
		if f.KalkaID == kalkaID {
			add(s.file(nowDir, rel))
		}
	}
	for rel, es := range s.ix.Earlier {
		for _, e := range es {
			add(s.earlierFile(rel, e.Stamp))
		}
	}
	for _, t := range s.ix.Trash {
		if t.KalkaID == kalkaID {
			add(s.trashFile(t))
		}
	}
	return out
}

// Count counts the time since the last call. More than a day counts as one
// day, and a clock set back as nothing: a clock that jumps, or a computer
// that was off for a month, takes no text away.
func (s *Set) Count(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ix.Last.IsZero() {
		s.ix.Seen += min(max(int64(now.Sub(s.ix.Last)/time.Second), 0), day)
	}
	s.ix.Last, s.dirty = now.UTC(), true
}

// Mark counts a file that lies elsewhere, from now if it is new here, and
// says for how many seconds it has been counted.
func (s *Set) Mark(name string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	since, ok := s.ix.Marks[name]
	if !ok {
		since = s.ix.Seen
		s.ix.Marks[name], s.dirty = since, true
	}
	return s.ix.Seen - since
}

// Unmark forgets the marks that keep does not want.
func (s *Set) Unmark(keep func(name string) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for n := range s.ix.Marks {
		if !keep(n) {
			delete(s.ix.Marks, n)
			s.dirty = true
		}
	}
}

// Age is how many seconds have been counted since since.
func (s *Set) Age(since int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ix.Seen - since
}

// Past says whether an age is over days. No age is over a negative number
// of days, which is forever.
func Past(age int64, days int) bool { return days >= 0 && age >= int64(days)*day }

// Older counts the earlier copies and the texts in the trash that are past
// days.
func (s *Set) Older(days int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, es := range s.ix.Earlier {
		for _, e := range es {
			if Past(s.ix.Seen-e.Since, days) {
				n++
			}
		}
	}
	for _, t := range s.ix.Trash {
		if Past(s.ix.Seen-t.Since, days) {
			n++
		}
	}
	return n
}

// All counts every copy.
func (s *Set) All() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.ix.Files) + len(s.ix.Trash)
	for _, es := range s.ix.Earlier {
		n += len(es)
	}
	return n
}

// Expire removes the earlier copies and the texts in the trash that are
// past days. The last text of a file stays.
func (s *Set) Expire(days int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for rel, es := range s.ix.Earlier {
		var left []Earlier
		for _, e := range es {
			if Past(s.ix.Seen-e.Since, days) {
				err := s.remove(s.earlierFile(rel, e.Stamp))
				if err == nil {
					continue
				}
				errs = append(errs, err)
			}
			left = append(left, e)
		}
		if len(left) != len(es) {
			s.setEarlier(rel, left)
		}
	}
	var left []Trashed
	for _, t := range s.ix.Trash {
		if Past(s.ix.Seen-t.Since, days) {
			err := s.remove(s.trashFile(t))
			if err == nil {
				s.dirty = true
				continue
			}
			errs = append(errs, err)
		}
		left = append(left, t)
	}
	s.ix.Trash = left
	return errors.Join(errs...)
}

// Save writes the index, if anything changed.
func (s *Set) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty || len(s.ix.Files)+len(s.ix.Trash)+len(s.ix.Earlier) == 0 && !exists(s.dir) {
		return nil
	}
	raw, err := json.MarshalIndent(s.ix, "", " ")
	if err != nil {
		return err
	}
	if err := fsutil.WritePrivate(filepath.Join(s.dir, indexFile), raw); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// Every opens the copies of every folder root holds, but not those in
// except.
func Every(root, except string, now time.Time) []*Set {
	paths, _ := filepath.Glob(filepath.Join(root, "*", indexFile))
	var out []*Set
	for _, p := range paths {
		if dir := filepath.Dir(p); dir != except {
			out = append(out, openAt(dir, "", now))
		}
	}
	return out
}

// Clear removes every copy of the set from the disk.
func (s *Set) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for _, n := range []string{nowDir, earlierDir, trashDir, indexFile} {
		errs = append(errs, os.RemoveAll(filepath.Join(s.dir, n)))
	}
	_ = os.Remove(s.dir)
	s.ix = index{Folder: s.ix.Folder, Files: map[string]*File{}, Earlier: map[string][]Earlier{}, Marks: map[string]int64{}}
	return errors.Join(errs...)
}
