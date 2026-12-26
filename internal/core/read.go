package core

// Read marks: which entries of each team document the user has seen in
// the page, so "Needs you" lists what is new since they last looked
// (spec 11.3). Local state only, in read.json beside the config; it never
// leaves this machine and is never a waiting item.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/store"
)

// ReadFile holds the read marks.
const ReadFile = "read.json"

// readMarks is read.json: the entry ids seen, by kalka_id.
type readMarks struct {
	mu   sync.Mutex
	path string
	// held is everything held now: what the first start counts as seen.
	held func() map[string][]string
	// readOnly keeps no marks: a project page writes nothing, here or in
	// the folder (spec 14.1).
	readOnly bool
}

// readMarksFile is what read.json holds.
type readMarksFile struct {
	Docs map[string][]string `json:"docs"`
}

func newReadMarks(dir string, held func() map[string][]string) *readMarks {
	return &readMarks{path: filepath.Join(dir, ReadFile), held: held}
}

// All are the marks. A missing file is made from everything held (Run asks
// at start), so a first start lists nothing as new.
func (r *readMarks) All() map[string][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.load()
}

// Add records ids as seen of the document, and says whether one was new.
// What was seen before is kept: a merge can drop and bring back.
func (r *readMarks) Add(id string, ids []string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	docs := r.load()
	old := docs[id]
	seen := map[string]bool{}
	for _, x := range old {
		seen[x] = true
	}
	changed := len(old) != len(ids)
	for _, x := range ids {
		changed = changed || !seen[x]
	}
	if !changed {
		return false, nil
	}
	now := map[string]bool{}
	for _, x := range ids {
		now[x] = true
	}
	for _, x := range old {
		if !now[x] {
			ids = append(ids, x)
		}
	}
	docs[id] = ids
	return true, r.save(docs)
}

func (r *readMarks) load() map[string][]string {
	var f readMarksFile
	raw, err := os.ReadFile(r.path)
	if err == nil && json.Unmarshal(raw, &f) == nil && f.Docs != nil {
		return f.Docs
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return map[string][]string{}
	}
	docs := r.held()
	_ = r.save(docs)
	return docs
}

func (r *readMarks) save(docs map[string][]string) error {
	if r.readOnly {
		return nil
	}
	raw, err := json.Marshal(readMarksFile{docs})
	if err != nil {
		return err
	}
	return fsutil.WritePrivate(r.path, raw)
}

// Unread is a team document with entries the user has not seen.
type Unread struct {
	Path     string `json:"path"`
	Rel      string `json:"rel"`
	KalkaID  string `json:"kalka_id"`
	Title    string `json:"title"`
	Team     string `json:"team"`
	Owner    string `json:"owner,omitempty"`
	Mine     bool   `json:"mine,omitempty"`
	Comments int    `json:"comments"`
	// Deviations are counted apart: what was done differently; and
	// approvals, by the owner (spec 6.18).
	Deviations int      `json:"deviations"`
	Approvals  int      `json:"approvals"`
	Authors    []string `json:"authors"`
	// Never: someone else's document arrived and was never opened here.
	Never bool      `json:"never,omitempty"`
	Since time.Time `json:"since,omitzero"`
}

// newKinds are the entries that count as new to read.
var newKinds = map[string]bool{bp.KindComment: true, bp.KindDeviation: true, bp.KindApproved: true}

// heldNotes are the entry ids of every document held, by kalka_id.
func (d *Node) heldNotes() map[string][]string {
	out := map[string][]string{}
	for _, in := range d.Store.List() {
		if in.KalkaID != "" {
			out[in.KalkaID] = noteIDs(in.Notes)
		}
	}
	return out
}

func noteIDs(ns []store.Note) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.ID)
	}
	return out
}

// MarkRead records every entry the document holds now as seen.
func (d *Node) MarkRead(path string) error {
	in, ok := d.Store.Info(d.resolve(path))
	if !ok || in.KalkaID == "" {
		return nil
	}
	changed, err := d.read.Add(in.KalkaID, noteIDs(in.Notes))
	if changed {
		d.bus.Publish(BusEvent{Type: "waiting"})
	}
	return err
}

// Unread lists the team documents with comments or deviations by others
// that the user has not seen here, oldest news first.
func (d *Node) Unread() []Unread {
	marks := d.read.All()
	teams := map[string]string{}
	for _, t := range d.teamDirs() {
		teams[filepath.Base(t.Dir)] = t.Name
	}
	out := []Unread{}
	for _, in := range d.Store.List() {
		team, ok := teams[in.Scope]
		if !ok || in.KalkaID == "" || in.ParseError != "" {
			continue
		}
		seen, opened := marks[in.KalkaID]
		known := map[string]bool{}
		for _, id := range seen {
			known[id] = true
		}
		mine := bp.SameEmail(in.Owner, d.self.Email)
		u := Unread{Path: in.Path, Rel: in.Rel, KalkaID: in.KalkaID, Title: in.Title, Team: team, Owner: in.Owner,
			Mine: mine, Never: !opened && !mine}
		who := map[string]bool{}
		for _, n := range in.Notes {
			if known[n.ID] || !newKinds[n.Kind] || bp.SameEmail(n.Author, d.self.Email) {
				continue
			}
			switch n.Kind {
			case bp.KindDeviation:
				u.Deviations++
			case bp.KindApproved:
				u.Approvals++
			default:
				u.Comments++
			}
			if !who[n.Author] {
				who[n.Author] = true
				u.Authors = append(u.Authors, n.Author)
			}
			if u.Since.IsZero() || n.At.Before(u.Since) {
				u.Since = n.At
			}
		}
		if u.Comments+u.Deviations+u.Approvals == 0 && !u.Never {
			continue
		}
		if u.Authors == nil {
			u.Authors = []string{}
		}
		if u.Since.IsZero() {
			u.Since = in.Modified
		}
		out = append(out, u)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Since.Before(out[j].Since) })
	return out
}

// UnreadCounts is the number of unseen comments, deviations and
// approvals per document path, for the lists' "N new".
func (d *Node) UnreadCounts() map[string]int {
	out := map[string]int{}
	if d.project != nil {
		return out // nothing is new in a project folder: it has no comments
	}
	for _, u := range d.Unread() {
		out[u.Path] = u.Comments + u.Deviations + u.Approvals
	}
	return out
}
