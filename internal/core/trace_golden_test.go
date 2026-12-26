package core

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/docfolder"
)

var updateTraces = flag.Bool("update-traces", false, "rewrite testdata/trace/plain.golden.json")

// plainTrace is what a reader gets of a trace that uses no contract
// keyword: its validation and its divergences, the graph's and the
// reader's (docs/trace.md 5.2 and 5.3).
type plainTrace struct {
	Errors      []bp.TraceError `json:"errors,omitempty"`
	Warnings    []bp.TraceError `json:"warnings,omitempty"`
	Divergences []bp.Divergence `json:"divergences"`
	Graph       int             `json:"graph"`
}

type plainFile struct {
	Problems []bp.Problem `json:"problems"`
	Traces   []plainTrace `json:"traces"`
}

// Contract keywords add to the language and change nothing without them
// (docs/trace.md 6.3): every trace of the samples, the test corpora and
// the design folder that uses none reads, validates and diverges, byte for
// byte, as the golden file says. A file added later is not in it.
func TestPlainTracesGolden(t *testing.T) {
	root := filepath.Join("..", "..")
	golden := filepath.Join(root, "testdata", "trace", "plain.golden.json")
	node := newWorld(t).node("alice@library.example")
	got := map[string]plainFile{}
	for _, dir := range []string{"samples/blueprints", "testdata/check/corpus", "testdata/golden", "design"} {
		folder := docfolder.New(filepath.Join(root, filepath.FromSlash(dir)))
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || filepath.Ext(p) != ".md" || strings.Contains(p, ".kalka") {
				return err
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			doc, err := bp.Parse(raw)
			if err != nil || len(doc.Traces()) == 0 {
				return nil
			}
			f := plainFile{Problems: check.Document(doc, check.Options{Domains: folder.Tree(), Docs: folder}).Problems}
			views, _ := node.d.refViews(doc, nil, func() {})
			for _, v := range views {
				f.Traces = append(f.Traces, plainTrace{v.Errors, v.Warnings, v.Divergences, v.Graph})
			}
			rel, _ := filepath.Rel(root, p)
			got[filepath.ToSlash(rel)] = f
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if *updateTraces {
		b, _ := json.MarshalIndent(got, "", " ")
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]json.RawMessage
	if err := json.Unmarshal(raw, &want); err != nil || len(want) < 8 {
		t.Fatalf("%d files, %v", len(want), err)
	}
	for name, w := range want {
		f, ok := got[name]
		if !ok {
			t.Errorf("%s is in the golden file and not here", name)
			continue
		}
		g, _ := json.MarshalIndent(f, " ", " ")
		if string(g) != string(w) {
			t.Errorf("%s changed\n got %s\nwant %s", name, g, w)
		}
	}
}
