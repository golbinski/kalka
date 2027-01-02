package fsutil

import (
	"path/filepath"
	"strings"
)

// Inside says whether path is dir or below it, whatever links lead there.
func Inside(dir, path string) bool {
	_, ok := below(real(dir), real(path))
	return ok
}

// Within is where path lies in dir, relative to it. A link to a file lies
// where it is, and where it leads.
func Within(dir, path string) (rel string, ok bool) {
	dir = real(dir)
	if rel, ok := below(dir, filepath.Join(real(filepath.Dir(path)), filepath.Base(path))); ok {
		return rel, true
	}
	return below(dir, real(path))
}

func below(dir, path string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	return rel, err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// real is path without links.
func real(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	// One that is not there is where its folder is.
	if r, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
		return filepath.Join(r, filepath.Base(p))
	}
	return p
}
