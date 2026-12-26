// Package identity holds the local key pair (spec 8.1). Trust in other
// keys comes from team logs only (spec 8.2).
package identity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/name"
)

// KeyFile lives in the config directory.
const KeyFile = "identity.key"

const keyHeader = name.Product + "-identity-v1"

// ErrNoKey means identity.key does not exist: kalka has not run here, or
// the key is gone.
var ErrNoKey = errors.New("no identity key: " + name.Product + " has not run on this machine, or the key is gone")

// ErrGone means that the key and its copy are gone on a computer that is
// set up. A new key is made only when somebody asks for one: the teams
// know the old one (spec 8.1).
var ErrGone = fmt.Errorf("this computer's key is gone, and your teams know you by it: `%[1]s setup --key <file>` takes it from a backup, `%[1]s setup --new-key` goes on with a new one", name.Binary)

// LoadKey reads identity.key from dir; it never creates one.
func LoadKey(dir string) (ed25519.PrivateKey, error) {
	path := filepath.Join(dir, KeyFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoKey
	}
	if err != nil {
		return nil, err
	}
	return parseKey(path, raw)
}

// Load reads the key of dir and keeps a copy of it in copyDir, or puts the
// copy back when the key is missing; restored says so. It never makes a
// key: without both it returns ErrGone. With copyDir "" there is no copy.
func Load(dir, copyDir string) (key ed25519.PrivateKey, restored bool, err error) {
	path := filepath.Join(dir, KeyFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if copyDir == "" {
			return nil, false, ErrGone
		}
		kept := filepath.Join(copyDir, KeyFile)
		if raw, err = os.ReadFile(kept); err != nil {
			return nil, false, ErrGone
		}
		if key, err = parseKey(kept, raw); err != nil {
			return nil, false, ErrGone
		}
		return key, true, fsutil.WritePrivate(path, raw)
	}
	if err != nil {
		return nil, false, err
	}
	if key, err = parseKey(path, raw); err != nil {
		return nil, false, err
	}
	keepCopy(copyDir, raw)
	return key, false, nil
}

// keepCopy keeps a copy of the key; without one kalka works as well.
func keepCopy(copyDir string, raw []byte) {
	if copyDir == "" {
		return
	}
	kept := filepath.Join(copyDir, KeyFile)
	if old, err := os.ReadFile(kept); err != nil || !bytes.Equal(old, raw) {
		_ = fsutil.WritePrivate(kept, raw)
	}
}

// Create makes a new key in dir, which must have none, and its copy.
func Create(dir, copyDir string) (ed25519.PrivateKey, error) {
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return nil, err
	}
	return Take(dir, copyDir, []byte(keyHeader+"\n"+base64.StdEncoding.EncodeToString(seed)+"\n"))
}

// Take makes raw, the content of a key file, the key of dir. It does not
// replace a key that is there.
func Take(dir, copyDir string, raw []byte) (ed25519.PrivateKey, error) {
	key, err := parseKey("the file", raw)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, KeyFile)
	if _, err := os.Lstat(path); err == nil {
		return nil, fmt.Errorf("there is a key already: %s", path)
	}
	if err := fsutil.WritePrivate(path, raw); err != nil {
		return nil, err
	}
	keepCopy(copyDir, raw)
	return key, nil
}

func parseKey(path string, raw []byte) (ed25519.PrivateKey, error) {
	lines := strings.Fields(string(raw))
	if len(lines) != 2 || lines[0] != keyHeader {
		return nil, fmt.Errorf("%s is not a %s identity key", path, name.Product)
	}
	seed, err := base64.StdEncoding.DecodeString(lines[1])
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is damaged", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
