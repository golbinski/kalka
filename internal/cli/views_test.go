package cli

// Definition of done (spec 12.4): check, invariants, context and graph are
// pure functions of the files. A document checked outside the folder, with
// the folder named by --domain, prints what it prints in place.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// kalka: kalka.language#same-answer
func TestViewsOutsideTheFolder(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", "..", "samples", "blueprints"))
	for _, c := range []struct{ file, domain string }{
		{"lending/online-renewals.md", "lending"},
		{"library/return-creates-hold.md", "library"},
	} {
		in := filepath.Join(root, filepath.FromSlash(c.file))
		raw, err := os.ReadFile(in)
		if err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(t.TempDir(), filepath.Base(in))
		if err := os.WriteFile(out, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		dom := filepath.Join(root, c.domain)
		for _, cmd := range [][]string{{"check", "--json", "--verbose"}, {"invariants", "--json"}, {"context"}, {"context", "--json", "--full"}, {"graph", "--json"}} {
			run := func(path string) string {
				var o, e bytes.Buffer
				Run(append(append(append([]string{}, cmd...), "--domain", dom), path), nil, &o, &e)
				s := o.String() + e.String()
				// JSON doubles a Windows path's backslashes.
				q, _ := json.Marshal(path)
				for _, p := range []string{string(q[1 : len(q)-1]), path, filepath.ToSlash(path)} {
					s = strings.ReplaceAll(s, p, "<file>")
				}
				return s
			}
			a, b := run(in), run(out)
			if a != b {
				t.Errorf("%s %v differs outside the folder:\n--- in place\n%s\n--- outside\n%s", c.file, cmd, a, b)
			}
			if again := run(in); again != a {
				t.Errorf("%s %v differs between two runs", c.file, cmd)
			}
		}
	}
}
