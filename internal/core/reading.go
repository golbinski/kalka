package core

import (
	"path/filepath"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/store"
)

// reading is what one answer reads of the folder: the list, each document and
// each version of a domain once. It lives as long as the answer, so it is
// never stale, and it is for one goroutine. The store keeps what it parsed
// from one reading to the next (store.Read), and the documents here are shared
// with other readers: never change one.
type reading struct {
	d        *Node
	list     []store.Info
	dirs     []teamDir
	listed   bool
	dirsRead bool
	files    map[string]*store.File
	official map[*bp.Document]*bp.Document
	versions map[[2]string]map[int64]*bp.Document
	moved    map[[2]string][]movedStub
	// rels are the documents given to the checker, by path relative to the
	// folder.
	rels map[*bp.Document]string
}

func (d *Node) reading() *reading {
	return &reading{d: d, files: map[string]*store.File{}, official: map[*bp.Document]*bp.Document{}, versions: map[[2]string]map[int64]*bp.Document{},
		moved: map[[2]string][]movedStub{}, rels: map[*bp.Document]string{}}
}

// all is Store.List.
func (r *reading) all() []store.Info {
	if !r.listed {
		r.list, r.listed = r.d.Store.List(), true
	}
	return r.list
}

func (r *reading) teamDirs() []teamDir {
	if !r.dirsRead {
		r.dirs, r.dirsRead = r.d.teamDirs(), true
	}
	return r.dirs
}

// file is the document at a path of the list, nil when it cannot be read.
func (r *reading) file(path string) *store.File {
	f, ok := r.files[path]
	if !ok {
		f, _ = r.d.Store.Read(path)
		r.files[path] = f
	}
	return f
}

// released is the document at path as its latest release says (spec
// 6.19), as docfolder.Folder reads it: itself when its plan is that release's
// or it has none, else that release's snapshot when kept. A non-owner's
// stray edits, or the owner's unreleased ones, never reach what others'
// documents are checked against.
func (r *reading) released(f *store.File) *bp.Document {
	doc, ok := r.official[f.Doc]
	if !ok {
		doc = f.Doc
		if rel, _, ok := f.Doc.FileRelease(); ok && !rel.Deleted && rel.Plan != f.Doc.PlanHash() {
			if snap := r.version(f, rel.Version); snap != nil && snap.PlanHash() == rel.Plan {
				doc = snap
			}
		}
		r.official[f.Doc] = doc
	}
	return doc
}

// version is a kept version of the document f, nil when it is not here.
func (r *reading) version(f *store.File, v int64) *bp.Document {
	rel, err := filepath.Rel(r.d.Store.Dir(), f.Path)
	scope := store.ScopeOf(rel)
	if err != nil || scope == "" {
		return nil
	}
	doc, _ := r.d.Store.ReadVersion(filepath.Join(r.d.Store.Dir(), scope), f.Doc.KalkaID(), v)
	return doc
}

// findDomain lists the live documents of a domain of a team; in a project
// folder also those that name no team.
func (r *reading) findDomain(team, domain string) []store.Info {
	var out, none []store.Info
	for _, in := range r.all() {
		switch {
		case in.Domain != domain:
		case in.Team == team:
			out = append(out, in)
		case in.Team == "" && r.d.project != nil:
			none = append(none, in)
		}
	}
	return append(out, none...)
}

// domains are the domains held here, for the checker.
func (r *reading) domains() storeDomains { return storeDomains{r} }

// options are what the checker reads the document at path against.
func (r *reading) options(path string) check.Options {
	return check.Options{Domains: r.domains(), Docs: r.docsAt(path)}
}

// released is reading.released for one document.
func (d *Node) released(path string, doc *bp.Document) *bp.Document {
	return d.reading().released(&store.File{Path: path, Doc: doc})
}

// docsAt is the plan graph seen from the document at path.
func (r *reading) docsAt(path string) storeDocs {
	rel, _ := filepath.Rel(r.d.Store.Dir(), path)
	return storeDocs{r, store.ScopeOf(rel)}
}
