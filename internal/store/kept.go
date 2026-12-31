package store

import (
	"bytes"
	"fmt"
	"os"
	"sync"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/fsutil"
)

// kept is what was parsed, so that a text is parsed again only when it has
// changed. The bytes decide, never a time: every file is read each time, and
// one whose bytes are those of the document kept needs no parsing. So nothing
// has to say that a file changed, and no change can be missed.
type kept struct {
	mu   sync.Mutex
	docs map[string]File    // by path; a version kept by its zip's path and number
	zips map[string]keptZip // by path
	size int                // the bytes of both
}

// keptZip is the zip of a document's versions as unpacked. kalka never changes
// one in place, it puts a new file there, so another file tells of a change.
type keptZip struct {
	info     os.FileInfo
	versions map[int64][]byte
	size     int
}

// keptMax is how many bytes of text are kept. Above it all is dropped: a
// folder of that size only costs the time it did without.
var keptMax = 64 << 20

// parse is the document that raw is, the one kept under key when its bytes are
// the same. The document is shared: nobody may change it.
func (k *kept) parse(key string, raw []byte) (f File, fresh bool, err error) {
	k.mu.Lock()
	f, ok := k.docs[key]
	k.mu.Unlock()
	if ok && bytes.Equal(f.Raw, raw) {
		return f, false, nil
	}
	doc, err := bp.Parse(raw)
	if err != nil {
		k.drop(key)
		return File{}, true, err
	}
	f = File{Path: key, Raw: raw, Doc: doc}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.room(len(raw))
	if k.docs == nil {
		k.docs = map[string]File{}
	}
	k.size += len(raw) - len(k.docs[key].Raw)
	k.docs[key] = f
	return f, true, nil
}

// room drops everything when n bytes more would be too many.
func (k *kept) room(n int) {
	if k.size+n > keptMax {
		k.docs, k.zips, k.size = nil, nil, 0
	}
}

func (k *kept) drop(key string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.size -= len(k.docs[key].Raw)
	delete(k.docs, key)
}

// unpack is the zip at path as read gives it, the one kept when the file is
// the same. The map and its bytes are shared.
func (k *kept) unpack(path string, read func() map[int64][]byte) map[int64][]byte {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	k.mu.Lock()
	z, ok := k.zips[path]
	k.mu.Unlock()
	if ok && os.SameFile(z.info, info) && z.info.Size() == info.Size() && z.info.ModTime().Equal(info.ModTime()) {
		return z.versions
	}
	z = keptZip{info: info, versions: read()}
	for _, raw := range z.versions {
		z.size += len(raw)
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.room(z.size)
	if k.zips == nil {
		k.zips = map[string]keptZip{}
	}
	k.size += z.size - k.zips[path].size
	k.zips[path] = z
	return z.versions
}

// Read is Load for one who only reads: the document is shared, and parsed
// again only when the file has changed. Never change it or an entry of it; for
// that Load gives one of your own. path is one that List gives.
func (s *Store) Read(path string) (*File, error) {
	raw, err := fsutil.ReadFile(path)
	if err != nil {
		s.kept.drop(path)
		return nil, err
	}
	f, fresh, err := s.kept.parse(path, raw)
	if fresh {
		s.seen(path)
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// ReadAt is Read of a path that a person or a program gave.
func (s *Store) ReadAt(path string) (*File, error) {
	abs, ok := s.Contains(path)
	if !ok {
		return nil, fmt.Errorf("%s is not inside the blueprint folder %s", path, s.Dir())
	}
	return s.Read(abs)
}

// ReadVersion is Snapshot for one who only reads, as Read is Load: version v
// of the document kalkaID of the team folder at teamDir.
func (s *Store) ReadVersion(teamDir, kalkaID string, v int64) (*bp.Document, bool) {
	sn := s.SnapshotsAt(teamDir)
	raw, ok := sn.Get(kalkaID, v)
	if !ok {
		return nil, false
	}
	f, _, err := s.kept.parse(sn.plainPath(kalkaID, v), raw)
	return f.Doc, err == nil
}

// ReadTech is Read of a file that kalka keeps beside the documents, such as a
// tombstone, which is in no list.
func (s *Store) ReadTech(path string) (*bp.Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		s.kept.drop(path)
		return nil, err
	}
	f, _, err := s.kept.parse(path, raw)
	return f.Doc, err
}

// ReadID is Find for one who only reads. Of several files with the id it is
// none.
func (s *Store) ReadID(kalkaID string) *File {
	f, err := s.findBy(kalkaID, "", s.Read)
	if err != nil {
		return nil
	}
	return f
}
