package core

// A deletion that does not count (spec 20.6). A tombstone is a release, so
// it can stop counting like any other: when the reassignment it was signed
// on is discarded, or a team owner reassigned the document without having
// seen it. The document then comes back from its last copy, with its
// review log, and goes again when the deletion counts again.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/store"
)

// lastCopySuffix ends the name of a deleted document's last full copy in
// the trash.
func lastCopySuffix(id string) string { return "." + id[:8] + ".md" }

// lastCopy is the last full copy of a deleted document, from the team's
// trash; "" and nil when there is none.
func lastCopy(h *held, id string) (string, *bp.Document) {
	paths, _ := filepath.Glob(filepath.Join(trashDir(h), "*"+lastCopySuffix(id)))
	for _, p := range paths {
		if raw, err := os.ReadFile(p); err == nil {
			if doc, err := bp.Parse(raw); err == nil && doc.KalkaID() == id {
				return p, doc
			}
		}
	}
	return "", nil
}

// revive brings a document back whose deletion, held here as a tombstone,
// does not count: its last copy from the trash, merged with the live file
// if there is one, with the entries of in, a copy just received (nil when
// none), and with the tombstone's own entry, so that every peer can tell
// if the deletion counts again. It reports whether it did. The caller
// holds the document's lock.
func (d *Node) revive(h *held, id string, in *bp.Document) bool {
	stubPath := filepath.Join(tombDir(h), id+".md")
	raw, err := os.ReadFile(stubPath)
	if err != nil {
		return false
	}
	stub, err := bp.Parse(raw)
	if err != nil || stub.KalkaID() != id || !stub.Deleted() {
		return false // a withdrawn transfer's stub (spec 20.7)
	}
	live, err := d.Store.FindIn(h.dir.Dir, id)
	if err != nil {
		d.logf("bringing back %s: %v", id, err)
		return false
	}
	team := h.team()
	entries := entriesOf(stub)
	if in != nil {
		entries = append(entries, entriesOf(in)...)
	}
	if live != nil {
		entries = append(entries, entriesOf(live.Doc)...)
	}
	ch := merge.Releases(entries, id, team)
	if head, ok := ch.Head(); ok && head.Release.Deleted || !ok && !ch.Disputed {
		return false
	}

	copyPath, last := lastCopy(h, id)
	doc := last
	if live != nil {
		doc = live.Doc
	}
	if doc == nil && in == nil {
		return false // no text here: a peer who has the document sends it
	}
	for _, part := range []*bp.Document{last, in, stub} {
		if part == nil || part == doc {
			continue
		}
		res := merge.Docs(doc, part, team)
		if res.Outcome == merge.Rejected {
			d.logf("bringing back %s: %s", id, res.Detail)
			return false
		}
		doc = res.Doc
	}
	name := doc.Title()
	if last != nil {
		name = strings.TrimSuffix(filepath.Base(copyPath), lastCopySuffix(id))
	}

	text, err := store.PlanOnly(stub)
	if err == nil {
		err = aside(h).Put(id, text) // for deleteAgain
	}
	var path string
	switch {
	case err != nil:
	case live != nil:
		path, err = live.Path, d.Store.Update(live, doc)
	default:
		path, err = d.Store.CreateIn(h.dir.Dir, doc, name)
	}
	if err == nil {
		err = os.Remove(stubPath)
	}
	if err != nil {
		d.logf("bringing back %s: %v", id, err)
		return false
	}
	if last != nil && last.PlanHash() == doc.PlanHash() {
		_ = os.Remove(copyPath) // all of it is in the file again
	}
	path = d.placeArchived(h, path, false)
	by := ""
	for _, e := range entriesOf(stub) {
		if r, ok := e.Release(); ok && r.Deleted && r.Plan == stub.PlanHash() {
			by = e.Author
		}
	}
	d.logf("%s is back: the deletion by %s does not count", path, by)
	d.notice(Notice{Kind: NoticeRevived, Title: doc.Title(), Path: path, Team: h.dir.Name,
		Message: fmt.Sprintf("“%s” is back in %s: its deletion by %s does not count", doc.Title(), h.dir.Name, by)})
	d.bus.Publish(BusEvent{Type: "teams"})
	return true
}

// deleteAgain takes the live file f away again, when head, a deletion
// that did not count, is the latest version now. Without the stub's text
// here, a peer that has it sends the tombstone.
func (d *Node) deleteAgain(h *held, f *store.File, head merge.Link) {
	id := f.Doc.KalkaID()
	raw, ok := aside(h).Get(id, head.Release.Plan)
	if !ok {
		return
	}
	stub, err := bp.Parse(raw)
	if err == nil {
		keeps := merge.TombstoneKeeps(h.team(), id)
		var items []*bp.Item
		for _, e := range entriesOf(f.Doc) {
			if e.Valid() && keeps(e) {
				items = append(items, &bp.Item{Entry: e})
			}
		}
		stub, err = bp.Compose(stub, f.Doc.EOL(), nil, items)
	}
	if err == nil && !stub.Deleted() {
		err = errors.New("the tombstone's text does not match its release")
	}
	if err == nil {
		err = d.writeTombstone(h, stub, f)
	}
	if err != nil {
		d.logf("deleting %s again: %v", f.Path, err)
		return
	}
	d.logf("%s is deleted again: the deletion by %s counts", f.Path, head.Entry.Author)
}
