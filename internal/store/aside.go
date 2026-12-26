package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/golbinski/kalka/internal/fsutil"
)

// Aside keeps the texts of released versions that do not count at the
// moment (spec 6.19), under <team>/.kalka/void/<kalka_id>/<plan hash>.md.
// They are kept by plan hash because several texts can have been released
// as one version. A version can count again, when the operation that
// voided it is itself discarded, and its text may be nowhere else.
type Aside struct{ Dir string }

// AsideAt is the store of the team folder at teamDir.
func AsideAt(teamDir string) Aside { return Aside{Dir: filepath.Join(teamDir, ".kalka", "void")} }

// MkTech makes dir, a folder under a team's .kalka/, which gets the hidden
// attribute on Windows (spec 14): nothing technical lies beside the
// documents, and a dot-folder alone is not hidden in Explorer. It does not
// make the team's folder: when that is gone, somebody has to say whether
// the team comes back (spec 14.2).
func MkTech(dir string) error {
	tech := filepath.Dir(dir)
	if _, err := os.Stat(filepath.Dir(tech)); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	_ = fsutil.Hide(tech)
	return nil
}

var planRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (a Aside) path(id, plan string) (string, bool) {
	return filepath.Join(a.Dir, id, plan+".md"), validID(id) && planRe.MatchString(plan)
}

// Has reports whether any text of id is kept.
func (a Aside) Has(id string) bool {
	if !validID(id) {
		return false
	}
	ents, err := os.ReadDir(filepath.Join(a.Dir, id))
	return err == nil && len(ents) > 0
}

// Plans are the plan hashes of the texts kept of id.
func (a Aside) Plans(id string) []string {
	if !validID(id) {
		return nil
	}
	ents, _ := os.ReadDir(filepath.Join(a.Dir, id))
	var out []string
	for _, e := range ents {
		if plan, ok := strings.CutSuffix(e.Name(), ".md"); ok && planRe.MatchString(plan) {
			out = append(out, plan)
		}
	}
	return out
}

// Put keeps raw, a plan as PlanOnly gives it.
func (a Aside) Put(id string, raw []byte) error {
	p, ok := a.path(id, PlanHashOf(raw))
	if !ok {
		return fmt.Errorf("text of %q: not a plan", id)
	}
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	if err := MkTech(a.Dir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return fsutil.WriteAtomic(p, raw, nil)
}

// Get reads the text of id with this plan hash.
func (a Aside) Get(id, plan string) ([]byte, bool) {
	p, ok := a.path(id, plan)
	if !ok {
		return nil, false
	}
	raw, err := os.ReadFile(p)
	if err != nil || PlanHashOf(raw) != plan {
		return nil, false
	}
	return raw, true
}

// Remove drops one text.
func (a Aside) Remove(id, plan string) error {
	p, ok := a.path(id, plan)
	if !ok {
		return nil
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(p)) // only when empty
	return nil
}
