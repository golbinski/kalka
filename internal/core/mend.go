package core

// Making a team document whole again (spec 14.2, 20.4): in a team, neither
// deleting a file by hand nor writing over it was ever a deletion for the
// team. The keys and the review log go back round what was written.

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/copies"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/store"
)

func (k *keeper) status() (away bool, docs int, fault string) {
	k.mu.Lock()
	set, away, fault := k.set, k.away, k.fault
	k.mu.Unlock()
	if away && set != nil {
		docs = documentsIn(set)
	}
	return away, docs, fault
}

func documentsIn(set *copies.Set) (n int) {
	for rel := range set.Files() {
		if copies.IsDocument(rel) {
			n++
		}
	}
	return n
}

// What mend did.
type mended int

const (
	mendedNothing mended = iota
	mendedBack           // the file is there again
	mendedWrap           // the new text has its keys and its review again
	mendedEntries        // lost entries are back
)

// mend makes the team document at rel whole, whose last text is raw. It
// takes the document's lock. at is where the document is.
func (d *Node) mend(h *held, rel string, raw []byte) (at string, what mended) {
	kept, err := bp.Parse(raw)
	if err != nil || kept.KalkaID() == "" {
		return "", mendedNothing
	}
	unlock, ok := d.lockDoc(kept.KalkaID())
	if !ok {
		return "", mendedNothing // the next look takes it up
	}
	defer unlock()
	return d.mendLocked(h, rel, raw, kept)
}

func (d *Node) mendLocked(h *held, rel string, raw []byte, kept *bp.Document) (at string, what mended) {
	id := kept.KalkaID()
	at = filepath.Join(d.Store.Dir(), filepath.FromSlash(rel))
	fail := func(err error) (string, mended) {
		if !errors.Is(err, fsutil.ErrChanged) {
			d.logf("putting back %s: %v", rel, err)
		}
		return at, mendedNothing
	}
	f, err := d.Store.FindIn(h.dir.Dir, id)
	if err != nil {
		return at, mendedNothing // two files have the id: somebody has to choose
	}
	if f != nil {
		if f.Path != at {
			if _, err := os.Stat(at); err == nil {
				return f.Path, mendedNothing
			}
			if set := d.keep.copies(); set != nil {
				if to, ok := (ownWrites{d}).rel(f.Path); ok {
					d.copiesFailed(set.Moved(rel, to))
				}
			}
			at = f.Path
		}
		doc, lost := withEntriesOf(f.Doc, kept)
		if lost == 0 {
			return at, mendedNothing
		}
		if len(entriesOf(f.Doc)) == 0 {
			d.keepBefore(rel, raw)
		}
		if err := d.Store.Update(f, doc); err != nil {
			return fail(err)
		}
		d.logf("%s had lost %d entries of its review; kalka put them back", at, lost)
		return at, mendedEntries
	}
	if _, err := os.Stat(filepath.Join(tombDir(h), id+".md")); err == nil {
		return at, mendedNothing // deleted for the team
	}
	cur, err := os.ReadFile(at)
	switch {
	case errors.Is(err, os.ErrNotExist):
		cur = nil
	case err != nil:
		return fail(err)
	}
	if strings.TrimSpace(string(cur)) == "" {
		if err := d.Store.PutBack(at, raw, cur); err != nil {
			return fail(err)
		}
		d.logf("put back %s, which was deleted", at)
		return at, mendedBack
	}
	doc, err := wrap(cur, kept)
	if err != nil {
		return fail(err)
	}
	d.keepBefore(rel, raw)
	if err := d.Store.PutBack(at, doc.Bytes(), cur); err != nil {
		return fail(err)
	}
	d.logf("%s had lost its keys; kalka put them and the review back round the new text", at)
	return at, mendedWrap
}

// keepBefore keeps the text of rel before kalka makes the file whole.
func (d *Node) keepBefore(rel string, raw []byte) {
	if set := d.keep.copies(); set != nil {
		d.copiesFailed(set.KeepEarlier(rel, raw, d.now()))
	}
}

// withEntriesOf is doc with the valid entries of kept that it has lost,
// and how many those are. A text with a blocking diagnostic, such as a code
// fence that is never closed, stays as it is: the review log is in it, and
// kalka reads it again once the text is right.
func withEntriesOf(doc, kept *bp.Document) (*bp.Document, int) {
	if doc.Blocked() {
		return doc, 0
	}
	have := map[string]bool{}
	for _, e := range entriesOf(doc) {
		if e.Valid() {
			have[e.ID] = true
		}
	}
	lost := 0
	for _, e := range entriesOf(kept) {
		if e.Valid() && !have[e.ID] {
			lost++
		}
	}
	if lost == 0 {
		return doc, 0
	}
	lead, items := merge.Entries(doc, kept)
	out, err := bp.Compose(doc, doc.EOL(), lead, items)
	if err != nil || out.Blocked() {
		return doc, 0
	}
	return out, lost
}

// wrap puts the kalka_ keys and the review log of kept round the text cur,
// written in the place of the document. A key that cur still has stays as
// it is, unless cur has the id of another document: then its keys and its
// entries are that one's.
func wrap(cur []byte, kept *bp.Document) (*bp.Document, error) {
	doc, err := bp.Parse(cur)
	if err != nil {
		return nil, err
	}
	other := doc.KalkaID() != ""
	have := doc.Frontmatter().KalkaKeys()
	var keys []string
	for _, k := range slices.Sorted(maps.Keys(kept.Frontmatter().KalkaKeys())) {
		if _, ok := have[k]; !ok || other {
			keys = append(keys, k)
		}
	}
	doc.RestoreKeys(kept, keys)
	if doc, err = doc.Reparse(); err != nil {
		return nil, err
	}
	lead, items := kept.Lead(), kept.Items()
	if !other {
		lead, items = merge.Entries(doc, kept)
	}
	if doc, err = bp.Compose(doc, doc.EOL(), lead, items); err != nil {
		return nil, err
	}
	if doc.KalkaID() != kept.KalkaID() || doc.Blocked() {
		return nil, errors.New("the new text cannot take the document's keys")
	}
	return doc, nil
}

// bringBack puts the document id back in h before a teammate's copy is
// merged, when its file is gone or was written over and the next look has
// not come yet: merged first, the unreleased edits would be lost. The
// caller holds the document's lock.
func (d *Node) bringBack(h *held, id string) {
	set := d.keep.copies()
	if set == nil {
		return
	}
	for rel, f := range set.Files() {
		p := filepath.Join(d.Store.Dir(), filepath.FromSlash(rel))
		if f.KalkaID != id || !copies.IsDocument(rel) || !inDir(h.dir.Dir, p) {
			continue
		}
		raw, ok := set.Text(rel)
		if !ok {
			continue
		}
		if kept, err := bp.Parse(raw); err == nil && isTeamDoc(h, p, kept, false) == "" {
			d.mendLocked(h, rel, raw, kept)
		}
	}
}

// whole makes the document at path whole before something is signed on its
// review log: from its last text, and with the entries of every version of
// it that this computer knows (spec 7.3).
func (d *Node) whole(path string) error {
	path = d.resolve(path)
	h, err := d.heldAt(path)
	if err != nil {
		return nil // in Personal: nothing is signed for a team yet
	}
	rel, ok := ownWrites{d}.rel(path)
	if set := d.keep.copies(); set != nil && ok {
		if raw, ok := set.Text(rel); ok {
			if kept, err := bp.Parse(raw); err == nil && isTeamDoc(h, path, kept, false) == "" {
				if _, what := d.mend(h, rel, raw); what == mendedWrap {
					d.sayWrapped(kept.Title(), path, h)
				}
			}
		}
	}
	f, err := d.Store.Load(path)
	if err != nil || f.Doc.KalkaID() == "" || f.Doc.Blocked() {
		return nil // the caller says what is wrong with it
	}
	id := f.Doc.KalkaID()
	if d.deletedFor(h, id) {
		return nil // it can only go on as a new document
	}
	unlock, ok := d.lockDoc(id)
	if !ok {
		return errBusy
	}
	defer unlock()
	doc, lost := f.Doc, 0
	trust := merge.Trusted(h.team(), id, entriesOf(f.Doc))
	for _, k := range d.known(h, id) {
		var items []*bp.Item
		for _, e := range entriesOf(k) {
			if e.Valid() && (trust(e) || merge.VerifiedBy(h.team(), id, e)) {
				items = append(items, &bp.Item{Entry: e})
			}
		}
		signed, err := bp.Compose(k, k.EOL(), nil, items)
		if err != nil {
			continue
		}
		var n int
		doc, n = withEntriesOf(doc, signed)
		lost += n
	}
	if lost > 0 {
		if err := d.Store.Update(f, doc); err != nil {
			return err
		}
		d.logf("%s had lost %d entries of its review; kalka put them back", f.Path, lost)
	}
	return d.lacksRelease(h, id, doc)
}

// known are the texts of the document id that this computer has with a
// review log: its copies and its tombstone.
func (d *Node) known(h *held, id string) []*bp.Document {
	var raws [][]byte
	if set := d.keep.copies(); set != nil {
		raws = set.Texts(id)
	}
	if raw, err := os.ReadFile(filepath.Join(tombDir(h), id+".md")); err == nil {
		raws = append(raws, raw)
	}
	var out []*bp.Document
	for _, raw := range raws {
		if doc, err := bp.Parse(raw); err == nil && doc.KalkaID() == id {
			out = append(out, doc)
		}
	}
	return out
}

// lacksRelease refuses to build on a review log that does not have every
// release this computer knows of: a version number is released once (spec
// 7.3). The kept versions and the texts set aside hold the plans that were
// released, and each has an entry that names it.
func (d *Node) lacksRelease(h *held, id string, doc *bp.Document) error {
	released := map[string]bool{}
	for _, e := range entriesOf(doc) {
		if r, ok := e.Release(); ok {
			released[r.Plan] = true
		}
	}
	missing := func(which string) error {
		return &Error{Kind: KindEntriesMissing, Msg: fmt.Sprintf("%s is released already, but its entry is not in the file. Sync with a member who has it, or restore an earlier copy (`%s trash copies <file>`)", which, name.Binary)}
	}
	plans := d.snaps(h).Plans(id)
	for _, v := range slices.Sorted(maps.Keys(plans)) {
		if !released[plans[v]] {
			return missing(fmt.Sprintf("version %d", v))
		}
	}
	for _, plan := range store.AsideAt(h.dir.Dir).Plans(id) {
		if !released[plan] {
			return missing("a version of this document")
		}
	}
	return nil
}
