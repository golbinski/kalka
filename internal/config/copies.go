package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/golbinski/kalka/internal/name"
)

// CopiesDir is where kalka keeps its copies (spec 14.2): outside the
// blueprint folder, which can be deleted as a whole, and on Windows not in
// %APPDATA%, which travels between computers in some companies.
func CopiesDir() (string, error) {
	const sub = "copies"
	if d := os.Getenv(DirEnv); d != "" {
		return filepath.Join(d, sub), nil
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, name.Product, sub), nil
		}
		return "", errors.New("LOCALAPPDATA is not set")
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, name.Product, sub), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", name.Product, sub), nil
}

// Exists says whether dir has a config file: kalka is set up there.
func Exists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, FileName))
	return err == nil
}

// SetFolder changes the blueprint folder in the config file in dir, as
// SetRendezvous changes the server.
func SetFolder(dir, folder string) error { return setValue(dir, "folder", folder) }
