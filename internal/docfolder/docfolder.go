// Package docfolder reads documents and the released versions of domains
// from files and folders, for the checker.
package docfolder

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/store"
)

// Folder is a check.Domains read from files and folders: a version of a domain
// is its snapshot under the team folder's .kalka/snapshots/ (spec 6.19),
// or the live document when its plan is that version's (spec 12.4).
// A version counts only as the file's releases say (FileReleases), and a
// snapshot only when its plan is that release's. A document without
// kalka_team serves any team, so a repository's copy can be named with
// --domain; with no releases at all, the live file stands for the version
// it names, and one with neither team nor version is what a pin without a
// version reads (spec 14.1).
//
// It also serves the plan graph (Docs) from every document it read, and a
// domain's children (Siblings). Parents and children are read as released
// (spec 6.19): when a live file's plan differs from its latest release,
// that release's snapshot stands for it.
type Folder struct {
	byKey    map[string]map[int64]found
	byID     map[string]*bp.Document
	children map[string][]*bp.Document
	seen     map[string]bool
	// files are the documents of children, by where each was read.
	files    map[*bp.Document]string
	snapDirs map[string]string
	// live are the team/domain keys of live documents; moved, the moves
	// the tombstones of domains with no live document say (domain-moved).
	live  map[string]bool
	moved map[string]move
	// logs are the live documents of the domains, for their review logs.
	logs  map[string]*bp.Document
	logAt map[string]int // the level each was read at
	// searched: a folder or document was read beyond the files checked,
	// so a plan node missing here is missing, not merely not given.
	searched bool
	// plans are the documents of no domain, in the order read, and walked
	// says that a folder was read, where they would be. Archived ones are
	// left out.
	plans  []check.Held
	walked bool
	// dirs are the folders read whole. level counts the steps up from a file
	// named alone (Near): of two documents that say the same of themselves,
	// the one read at a lower level counts.
	dirs  map[string]bool
	level int
	part  string // Part
}

// found is one version: a live file, or a snapshot's bytes.
type found struct {
	path  string
	raw   []byte
	level int
}

func (x found) snapshot() bool { return x.raw != nil }

// New reads the domain documents under the paths, files or folders.
// Unreadable files are skipped.
func New(paths ...string) *Folder {
	f := &Folder{byKey: map[string]map[int64]found{}, byID: map[string]*bp.Document{}, children: map[string][]*bp.Document{}, seen: map[string]bool{}, files: map[*bp.Document]string{}, snapDirs: map[string]string{},
		live: map[string]bool{}, moved: map[string]move{}, logs: map[string]*bp.Document{}, dirs: map[string]bool{}, logAt: map[string]int{}}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		f.searched = true
		if !st.IsDir() {
			f.add(p)
			continue
		}
		f.read(p, nil)
	}
	return f
}

// read reads the documents of a folder and those below it, as far as the
// limit lets it, nil for none. A folder read before is not read again.
func (f *Folder) read(dir string, left *limit) {
	f.walked = true
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if left.reached() {
			return filepath.SkipAll
		}
		if left != nil {
			left.entries--
		}
		if d.IsDir() {
			if d.Name() == ".kalka" {
				f.tombstones(filepath.Join(path, "tombstones"))
			}
			if path != dir && (strings.HasPrefix(d.Name(), ".") || f.dirs[path] || left != nil && d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".md") {
			if left != nil {
				left.files--
			}
			f.add(path)
		}
		return nil
	})
	f.dirs[dir] = true
}

// move is where a domain went: its new team, and the version its first
// release there has.
type move struct {
	to   string
	next int64
}

// tombstones reads the stubs of domains that moved away (spec 20.6): they
// keep the release chain, so pins to the source keep resolving to its
// kept versions, and domain-moved names the new team.
func (f *Folder) tombstones(dir string) {
	es, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range es {
		path := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil || e.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			continue
		}
		stub, err := bp.Parse(raw)
		if err != nil || !stub.IsDomain() || stub.DomainName() == "" {
			continue
		}
		to, _, ok := strings.Cut(stub.MovedTo(), "/")
		if !ok {
			continue
		}
		var head int64
		for _, r := range stub.FileReleases() {
			if !r.Deleted {
				head = max(head, r.Version)
			}
		}
		f.moved[stub.Team()+"/"+stub.DomainName()] = move{to, head + 1}
		f.add(path)
	}
}

// DomainLog implements Logs: the live document of team/domain, or of a
// document naming no team.
func (f *Folder) DomainLog(team, domain string) *bp.Document {
	if d := f.logs[team+"/"+domain]; d != nil {
		return d
	}
	return f.logs["/"+domain]
}

// Moved implements Moves: only for a domain with no live document here.
func (f *Folder) Moved(team, domain string) (string, int64, bool) {
	k := team + "/" + domain
	m, ok := f.moved[k]
	if !ok || f.live[k] {
		return "", 0, false
	}
	return m.to, m.next, true
}

// Add reads one more file into the folder.
func (f *Folder) Add(path string) { f.add(path) }

// snapshots is the snapshot store of the team folder holding path: the
// nearest folder above it with a .kalka folder. Read explicitly, since
// the walk skips dot-folders.
func (f *Folder) snapshots(path string) (store.Snapshots, bool) {
	dir := filepath.Dir(path)
	if sd, ok := f.snapDirs[dir]; ok {
		return store.Snapshots{Dir: sd}, sd != ""
	}
	sd := ""
	for d := dir; ; {
		if st, err := os.Stat(filepath.Join(d, ".kalka")); err == nil && st.IsDir() {
			sd = store.SnapshotDir(d)
			break
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	f.snapDirs[dir] = sd
	return store.Snapshots{Dir: sd}, sd != ""
}

// released is doc as its latest release says (spec 6.19): itself when its
// plan is that release's, or has no release; else that release's
// snapshot, when one is kept with that plan; else itself.
func (f *Folder) released(path string, doc *bp.Document) *bp.Document {
	r, _, ok := doc.FileRelease()
	if !ok || r.Deleted || r.Plan == doc.PlanHash() {
		return doc
	}
	if sn, ok := f.snapshots(path); ok {
		if raw, ok := sn.Get(doc.KalkaID(), r.Version); ok {
			if snap, err := bp.Parse(raw); err == nil && snap.PlanHash() == r.Plan {
				return snap
			}
		}
	}
	return doc
}

func (f *Folder) add(path string) {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if f.seen[path] {
		return
	}
	f.seen[path] = true
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) > bp.MaxFile {
		return
	}
	doc, err := bp.Parse(raw)
	if err != nil {
		return
	}
	if id := strings.ToLower(doc.KalkaID()); !doc.IsDomain() && (id == "" || f.byID[id] == nil) {
		rel := f.released(path, doc)
		if id != "" {
			f.byID[id] = rel
		}
		if p := strings.ToLower(doc.PlanParent()); p != "" {
			f.children[p] = append(f.children[p], rel)
		}
		f.files[rel] = path
		if _, archived := doc.Archived(); !archived {
			f.plans = append(f.plans, check.Held{Doc: rel, File: path, Docs: f})
		}
	}
	if !doc.IsDomain() || doc.DomainName() == "" {
		return
	}
	k := doc.Team() + "/" + doc.DomainName()
	if doc.MovedTo() == "" {
		f.live[k] = true
		if old, ok := f.logs[k]; !ok || f.logAt[k] == f.level && doc.DomainVersion() > old.DomainVersion() {
			f.logs[k], f.logAt[k] = doc, f.level
		}
	}
	put := func(v int64, x found) {
		x.level = f.level
		if f.byKey[k] == nil {
			f.byKey[k] = map[int64]found{}
		}
		if old, ok := f.byKey[k][v]; ok {
			if old.level < x.level {
				return
			}
			// A snapshot wins over a live file; between equals, the first path.
			if old.snapshot() != x.snapshot() {
				if old.snapshot() {
					return
				}
			} else if old.path <= x.path {
				return
			}
		}
		f.byKey[k][v] = x
	}
	releases := doc.FileReleases()
	if len(releases) == 0 {
		// With no team and no version it is what a pin without one names.
		if v := doc.DomainVersion(); v > 0 || doc.Team() == "" {
			put(v, found{path: path})
		}
		return
	}
	sn, hasSnaps := f.snapshots(path)
	for _, r := range releases {
		if r.Deleted {
			continue
		}
		if r.Plan == doc.PlanHash() {
			put(r.Version, found{path: path})
			continue
		}
		if !hasSnaps {
			continue
		}
		if raw, ok := sn.Get(doc.KalkaID(), r.Version); ok && store.PlanHashOf(raw) == r.Plan {
			put(r.Version, found{path: path, raw: raw})
		}
	}
}

// versions are those of team/domain, and of a document naming no team.
func (f *Folder) versions(team, domain string) map[int64]found {
	out := map[int64]found{}
	for _, k := range []string{"/" + domain, team + "/" + domain} {
		for v, x := range f.byKey[k] {
			out[v] = x
		}
	}
	return out
}

// Version implements Domains.
func (f *Folder) Version(team, domain string, v int64) *bp.Document {
	x, ok := f.versions(team, domain)[v]
	if !ok {
		return nil
	}
	raw := x.raw
	if raw == nil {
		var err error
		if raw, err = os.ReadFile(x.path); err != nil {
			return nil
		}
	}
	doc, err := bp.Parse(raw)
	if err != nil {
		return nil
	}
	return doc
}

// Latest implements Domains.
func (f *Folder) Latest(team, domain string) int64 {
	var vs []int64
	for v := range f.versions(team, domain) {
		vs = append(vs, v)
	}
	if len(vs) == 0 {
		return 0
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i] < vs[j] })
	return vs[len(vs)-1]
}

// ByID implements Docs.
func (f *Folder) ByID(id string) *bp.Document { return f.byID[strings.ToLower(id)] }

// Searched implements Searcher: whether documents beyond the files
// checked were read.
func (f *Folder) Searched() bool { return f.searched }

// File implements Filer: relative to the working directory, as files are
// named on the command line.
func (f *Folder) File(d *bp.Document) string { return fromHere(f.files[d]) }

// EveryPlan implements check.EveryPlan: of two files with one kalka_id, the
// first.
func (f *Folder) EveryPlan() ([]check.Held, bool) {
	out := make([]check.Held, 0, len(f.plans))
	for _, h := range f.plans {
		h.File = fromHere(h.File)
		out = append(out, h)
	}
	return out, f.walked
}

func fromHere(path string) string {
	if path == "" {
		return ""
	}
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil {
			path = rel
		}
	}
	return filepath.ToSlash(path)
}

// Children implements Docs.
func (f *Folder) Children(id string) []*bp.Document { return f.children[strings.ToLower(id)] }

// DomainChildren implements Siblings through domainChildren: the live
// documents, at their newest version, of the domains whose parent is
// domain.
func (f *Folder) domainChildren(team, domain string) []*bp.Document {
	var out []*bp.Document
	var keys []string
	for k := range f.byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	// Children may be of any team: a product team's subdomain under a
	// domain team's node (spec 6.12).
	for _, k := range keys {
		t, name, _ := strings.Cut(k, "/")
		doc := f.Version(t, name, f.Latest(t, name))
		if doc == nil {
			continue
		}
		if up, ok := doc.DomainParent(); ok && up.Domain == domain && (team == "" || t == "" || up.Team == team) {
			out = append(out, doc)
		}
	}
	return out
}

// EveryDomain implements check.EveryDomain: the domains with a version, or
// in a repository without one.
func (f *Folder) EveryDomain() []check.HeldDomain {
	var out []check.HeldDomain
	for k, doc := range f.logs {
		if _, archived := doc.Archived(); archived || len(f.byKey[k]) == 0 {
			continue
		}
		team, name, _ := strings.Cut(k, "/")
		out = append(out, check.HeldDomain{Team: team, Name: name, Title: doc.Title()})
	}
	return out
}

// FolderSiblings adapts a Folder to Siblings.
type folderSiblings struct{ *Folder }

func (s folderSiblings) Children(team, domain string) []*bp.Document {
	return s.domainChildren(team, domain)
}

// Tree is the folder as Domains with Siblings, for the checker.
func (f *Folder) Tree() check.Domains { return folderSiblings{f} }
