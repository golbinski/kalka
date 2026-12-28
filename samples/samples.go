// Package samples holds the samples, a folder for each, built into kalka, so
// that whoever installed it can look at them (spec 12.1).
package samples

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/golbinski/kalka/internal/fsutil"
)

//go:embed */*.md lending/.kalka
var files embed.FS

// Folder is where the samples are unpacked: a folder of kalka's own in the
// configuration folder. As a project folder it is named samples.
func Folder(configDir string) string { return filepath.Join(configDir, "samples") }

// Unpack makes the samples' folder hold the samples of this kalka and
// nothing else, and returns it. A file that is right is not written.
func Unpack(configDir string) (string, error) {
	if configDir == "" {
		return "", errors.New("there is no configuration folder")
	}
	dir := Folder(configDir)
	if err := drop(dir); err != nil {
		return "", err
	}
	return dir, fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		to := filepath.Join(dir, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		b, err := files.ReadFile(p)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, b) {
			return nil
		}
		return fsutil.WriteAtomic(to, b, nil)
	})
}

// Refresh unpacks the samples again where they were unpacked before: a new
// kalka may have others.
func Refresh(configDir string) error {
	if _, err := os.Stat(Folder(configDir)); err != nil {
		return nil
	}
	_, err := Unpack(configDir)
	return err
}

// drop removes what is no sample, or no longer one. A name with a dot that
// kalka did not put there is the system's, or a file being written.
func drop(dir string) error {
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		is, err := fs.Stat(files, filepath.ToSlash(rel))
		if err == nil && is.IsDir() == d.IsDir() {
			return nil
		}
		if err != nil && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if err := os.RemoveAll(p); err != nil {
			return err
		}
		if d.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
