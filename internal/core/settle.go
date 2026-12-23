package core

// The official text (spec 6.19, 7.5). Which releases count can change
// without a new release: an operation that voided one can itself be
// discarded. The file then has to show the version that counts now.

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/merge"
	"github.com/golbinski/kalka/internal/store"
	"github.com/golbinski/kalka/internal/syncproto"
)

func aside(h *held) store.Aside { return store.AsideAt(h.dir.Dir) }

// restoreCounted brings back the kept texts of versions that count again,
// and reports whether the head's was among them.
func (d *Node) restoreCounted(h *held, id string, ch merge.ReleaseChain) bool {
	as := aside(h)
	if !as.Has(id) {
		return false
	}
	back := false
	head, _ := ch.Head()
	for v, plan := range countedIn(ch) {
		raw, ok := as.Get(id, plan)
		if !ok {
			continue
		}
		if err := d.putSnapshot(h, id, v, raw); err != nil {
			d.logf("bringing back v%d of %s: %v", v, id, err)
			continue
		}
		if err := as.Remove(id, plan); err != nil {
			d.logf("bringing back v%d of %s: %v", v, id, err)
		}
		back = back || v == head.Release.Version
	}
	return back
}

// officialText is the plan of the latest version that counts, from doc
// itself or from the kept versions. ok is false when that text is not
// here; it is true, with nil, when there is no such version.
func (d *Node) officialText(h *held, doc *bp.Document, ch merge.ReleaseChain) (text *bp.Document, ok bool) {
	head, released := ch.Head()
	if !released || head.Release.Deleted {
		return nil, true
	}
	if doc.PlanHash() == head.Release.Plan {
		return doc, true
	}
	raw, kept := d.snaps(h).Get(doc.KalkaID(), head.Release.Version)
	if !kept {
		return nil, false
	}
	text, err := bp.Parse(raw)
	if err != nil || text.PlanHash() != head.Release.Plan {
		return nil, false
	}
	return text, true
}

// settle makes the live file of id show the version that counts, when it
// shows one that does not any more (spec 7.5). arrived says that the text
// of that version has only just come. It takes the document's lock, and
// reports false when the document stayed busy: settleLater tries again.
func (d *Node) settle(h *held, id string, arrived bool) bool {
	unlock, ok := d.Store.Lock(id, syncproto.LockWait)
	if !ok {
		d.logf("%s is busy; its text is brought up to date once it is free", id)
		d.settleLater(h.dir.Team, id, arrived)
		return false
	}
	defer unlock()
	d.settleLocked(h, id, arrived)
	return true
}

// settleLater tries again what a busy document kept from being done: its
// text, and the release a new owner owes. No later session would, as both
// sides hold the same by then; a stop leaves it to the next start.
func (d *Node) settleLater(team, id string, arrived bool) {
	r := d.repl
	r.mu.Lock()
	defer r.mu.Unlock()
	again, waiting := r.later[id]
	r.later[id] = again || arrived
	if waiting {
		return
	}
	time.AfterFunc(syncproto.LockWait, func() {
		r.mu.Lock()
		arrived := r.later[id]
		delete(r.later, id)
		r.mu.Unlock()
		if d.isStopping() {
			return
		}
		d.background(func() {
			if h, err := d.heldTeam(team); err == nil && h.isMember(d.self.Email, d.pub) {
				if d.settle(h, id, arrived) {
					d.takeReassigned(h, id, "")
				}
			}
		})
	})
}

func (d *Node) settleLocked(h *held, id string, arrived bool) {
	d.revive(h, id, nil)
	for attempt := 0; attempt < 3; attempt++ {
		f, err := d.Store.FindIn(h.dir.Dir, id)
		if err != nil || f == nil || isTeamDoc(h, f.Path, f.Doc, false) != "" {
			return
		}
		ch := merge.Releases(entriesOf(f.Doc), id, h.team())
		if head, ok := ch.Head(); ok && head.Release.Deleted {
			d.deleteAgain(h, f, head)
			return
		}
		arrived = d.restoreCounted(h, id, ch) || arrived
		d.pruneSnapshots(h, f.Doc)
		text, ok := d.officialText(h, f.Doc, ch)
		if !ok || text == nil || !merge.GivesWay(f.Doc, ch, arrived) {
			return
		}
		doc, err := bp.Compose(text, f.Doc.EOL(), f.Doc.Lead(), f.Doc.Items())
		if err != nil || doc.PlanHash() != text.PlanHash() {
			d.logf("%s cannot take the text of its latest version: %v", f.Path, err)
			return
		}
		kept := d.keepDisplaced(h, f.Doc, doc, f.Path)
		err = d.Store.Update(f, doc)
		if errors.Is(err, fsutil.ErrChanged) {
			removeCopy(kept)
			continue
		}
		if err != nil {
			d.logf("%s cannot take the text of its latest version: %v", f.Path, err)
			return
		}
		head, _ := ch.Head()
		d.logf("%s shows version %d again, the latest that counts", f.Path, head.Release.Version)
		_, was := f.Doc.Archived()
		d.placeArchived(h, f.Path, was)
		return
	}
}

// settleAll settles the documents of a team after its log changed.
func (d *Node) settleAll(h *held) {
	stubs, _ := filepath.Glob(filepath.Join(tombDir(h), "*.md"))
	for _, p := range stubs {
		d.settle(h, strings.TrimSuffix(filepath.Base(p), ".md"), false)
	}
	as := aside(h)
	for id, td := range d.replicaSet(h) {
		if !td.tomb && !td.pending && (td.item.Plan != td.doc.PlanHash() || as.Has(id)) {
			d.settle(h, id, false)
		}
	}
}

// textMissing is the refusal of an action that would build on a version
// whose text is not here.
func textMissing(v int64) error {
	return &Error{Kind: KindTextMissing, Msg: fmt.Sprintf("the text of version %d, the latest one, has not arrived on this computer yet, so nothing can be released over it: sync with a member who has it. If nobody has it, a team owner can reassign the document, and its owner then releases the text held here", v)}
}
