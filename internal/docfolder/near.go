package docfolder

import (
	"os"
	"path/filepath"
)

// What is read on nobody's word, only because a file beside it was named:
// a repository, or a home folder, can be large.
const (
	nearFiles   = 2000
	nearEntries = 50000
)

// Near reads the folder of a file that was named alone, and those below it.
// With missing, it goes on to the next folder up while missing says that
// something the file names is not there yet, to the root of the repository;
// without a repository it does not go up. What is nearer to the file counts
// first. It returns the highest folder read, "" for none, and whether the
// limit cut the search short.
//
// The documents are read as if their folder had been given: one not found is
// not known to be missing (Searched), as nobody said where they are.
func (f *Folder) Near(file string, missing func() bool) (highest string, cut bool) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", false
	}
	if _, err := os.Stat(abs); err != nil {
		return "", false
	}
	dir := filepath.Dir(abs)
	root := repository(dir)
	left := &limit{files: nearFiles, entries: nearEntries}
	for {
		f.read(dir, left)
		if root == "" || dir == root || left.reached() || missing == nil || !missing() {
			if dir != root || left.reached() {
				f.part = dir
			}
			return dir, left.reached()
		}
		dir = filepath.Dir(dir)
		f.level++
	}
}

// Part is the folder that Near read without knowing that nothing lies
// elsewhere, "" when the whole repository or a folder that was given was read.
func (f *Folder) Part() string { return fromHere(f.part) }

// repository is the root of the git repository that holds dir, "" for none.
func repository(dir string) string {
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		up := filepath.Dir(d)
		if up == d {
			return ""
		}
		d = up
	}
}

// limit is how much may still be read.
type limit struct{ files, entries int }

func (l *limit) reached() bool { return l != nil && (l.files <= 0 || l.entries <= 0) }
