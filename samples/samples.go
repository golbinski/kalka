// Package samples holds the samples, a folder for each, built into kalka so
// that `kalka samples`, the app and the Windows installer can copy them into
// Personal to try kalka with (spec 12.1).
package samples

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/store"
)

//go:embed */*.md
var files embed.FS

// Dir is the folder under Personal the samples are copied to.
const Dir = "samples"

// PendingFile, in the configuration folder, asks for the samples to be
// added when kalka is set up: the installer runs before setup.
const PendingFile = "add-samples"

// Seed copies the samples into <folder>/personal/samples, keeping their
// folders. A file that exists is left as it is, so seeding twice changes
// nothing. It returns the paths written, relative to the folder. A copy
// in Personal is a draft: a sample's kalka_team and review log, there to
// show a team's documents with `kalka context --domain`, are left out.
func Seed(folder string) ([]string, error) {
	if folder == "" {
		return nil, errors.New("no folder is set")
	}
	var written []string
	for _, p := range Names() {
		rel := path.Join(store.PersonalDir, Dir, p)
		ok, err := seed(p, filepath.Join(folder, filepath.FromSlash(rel)))
		if err != nil {
			return written, err
		}
		if ok {
			written = append(written, rel)
		}
	}
	return written, nil
}

// seed writes one sample to dst, unless a file is there.
func seed(p, dst string) (bool, error) {
	if _, err := os.Stat(dst); err == nil {
		return false, nil
	}
	b, err := files.ReadFile(p)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return false, err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := f.Write(personalCopy(b)); err != nil {
		f.Close()
		return false, err
	}
	return true, f.Close()
}

// Names are the samples' paths under personal/samples. A folder's README.md
// is not one: in Personal every Markdown file is listed as a blueprint.
func Names() []string {
	var out []string
	_ = fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path.Base(p) != "README.md" {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// Ask records in the configuration folder that the samples are to be
// added once kalka is set up.
func Ask(configDir string) error {
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, PendingFile), nil, 0o600)
}

// SeedIfAsked adds the samples when Ask was called, and forgets the
// request once they are in place.
func SeedIfAsked(configDir, folder string) ([]string, error) {
	p := filepath.Join(configDir, PendingFile)
	if _, err := os.Stat(p); err != nil {
		return nil, nil
	}
	written, err := Seed(folder)
	if err != nil {
		return written, err
	}
	return written, os.Remove(p)
}

// personalCopy is a sample as a Personal draft: without kalka_team and
// without its review log.
func personalCopy(b []byte) []byte {
	d, err := bp.Parse(b)
	if err != nil || d.Team() == "" && len(d.Items()) == 0 {
		return b
	}
	d.DeleteFrontmatter(bp.KeyTeam)
	return []byte("---\n" + bp.Normalize(d.Frontmatter().Inner()) + "\n---\n\n" + d.Body() + "\n")
}
