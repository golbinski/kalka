package cli

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/plugin"
	"github.com/golbinski/kalka/internal/rules"
)

// Exit codes of kalka check (spec 12.4).
const (
	checkClean    = 0
	checkErrors   = 1
	checkWarnings = 2
	checkUsage    = exitUsage
)

// checkOutput is the --json output: byte-identical for the same input,
// kalka version (spec 6.17).
type checkOutput struct {
	Kalka   string      `json:"kalka"`
	Files   []checkFile `json:"files"`
	Summary counts      `json:"summary"`
}

type checkFile struct {
	File        string       `json:"file"`
	Diagnostics []bp.Problem `json:"diagnostics"`
	Traces      []traceInfo  `json:"traces,omitempty"`
}

// counts are the diagnostics by severity (spec 6.17).
type counts struct {
	Blocking  int `json:"blocking"`
	Errors    int `json:"errors"`
	Warnings  int `json:"warnings"`
	Unchecked int `json:"unchecked"`
	Notes     int `json:"notes"`
}

func (c *counts) add(p bp.Problem) {
	switch p.Severity {
	case bp.Blocking:
		c.Blocking++
	case bp.Error:
		c.Errors++
	case bp.Warning:
		c.Warnings++
	case bp.Unchecked:
		c.Unchecked++
	default:
		c.Notes++
	}
}

// exit is check's exit code for these counts (spec 12.4): 1 for blocking
// or errors (and warnings with --strict), 2 for warnings, else 0.
func (c counts) exit(strict bool) int {
	switch {
	case c.Blocking+c.Errors > 0, c.Warnings > 0 && strict:
		return checkErrors
	case c.Warnings > 0:
		return checkWarnings
	}
	return checkClean
}

// printProblem writes one diagnostic as a line: where, the severity, the
// rule's id and title, and the message.
func printProblem(w io.Writer, file string, p bp.Problem) {
	fmt.Fprintf(w, "%s: %s [%s %s] %s\n", location(file, p), p.Severity, p.Rule, p.Title, p.Message)
}

// traceInfo is a trace block for agents: where it is, whether it is
// valid, and the divergences computed from its graph (spec 6.10).
type traceInfo struct {
	Index       int             `json:"index"`
	Line        int             `json:"line"`
	Section     string          `json:"section,omitempty"`
	Title       string          `json:"title,omitempty"`
	Valid       bool            `json:"valid"`
	Lanes       []string        `json:"lanes,omitempty"`
	Nodes       int             `json:"nodes"`
	Divergences []bp.Divergence `json:"divergences"`
}

func cmdCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	verbose := fs.Bool("verbose", false, "also print notes and the traces' divergences")
	explain := fs.String("explain", "", "print what a rule means, why it exists, and examples")
	strict := fs.Bool("strict", false, "warnings fail as errors do")
	withPlugins := fs.Bool("with-plugins", false, "resolve reference targets with the installed plugins")
	domain := fs.String("domain", "", "a document or a folder to read domain versions and plan nodes from (default the local folder)")
	base := fs.String("base", "", "a commit: also say what changed since in the domains a project folder's plans use (needs git)")
	paths, err := parseInterspersed(fs, args)
	if err != nil {
		return checkUsage
	}
	if *explain != "" {
		r, ok := rules.Lookup(*explain)
		if !ok {
			fmt.Fprintf(stderr, "check: no rule %s; kalka check --explain takes an id such as T013\n", *explain)
			return checkUsage
		}
		if *asJSON {
			writeJSON(stdout, r)
		} else {
			fmt.Fprint(stdout, rules.Explain(r))
		}
		return checkClean
	}
	if len(paths) == 0 {
		fmt.Fprintln(stderr, "check: name at least one file or folder")
		return checkUsage
	}
	files, err := expandPaths(paths)
	if err != nil {
		fmt.Fprintln(stderr, "check:", err)
		return checkUsage
	}
	folder := checkFolder(*domain, files)
	opt := check.Options{Domains: folder.Tree(), Docs: folder}
	if *base != "" {
		roots := paths
		if *domain != "" {
			roots = append([]string{*domain}, paths...)
		}
		dir, err := baseTree(*base, roots)
		if err != nil {
			fmt.Fprintln(stderr, "check: --base:", err)
			return checkUsage
		}
		defer os.RemoveAll(dir)
		opt.Base, opt.BaseName = check.NewFolder(dir).Tree(), *base
	}
	if *withPlugins {
		dir, _ := config.Dir()
		opt.Plugins = &plugin.Host{Dir: filepath.Join(dir, "plugins"), ExeDir: exeDir(), Log: io.Discard}
	}
	out := checkOutput{Kalka: version, Files: []checkFile{}}
	for _, f := range files {
		cf := checkPath(f, opt)
		for _, p := range cf.Diagnostics {
			out.Summary.add(p)
			if *asJSON || (p.Severity == bp.Note && !*verbose && !(*base != "" && p.Rule == "R002")) {
				continue
			}
			printProblem(stdout, f, p)
		}
		if *verbose && !*asJSON {
			for _, t := range cf.Traces {
				for _, d := range t.Divergences {
					fmt.Fprintf(stdout, "%s:%d: divergence: trace %d: %s %s", f, t.Line, t.Index+1, d.Class, d.Node)
					if len(d.Nodes) > 0 {
						fmt.Fprintf(stdout, " (%s)", strings.Join(d.Nodes, ", "))
					}
					if d.Lane != "" {
						fmt.Fprintf(stdout, " in %s", d.Lane)
					}
					if d.Detail != "" {
						fmt.Fprintf(stdout, ": %s", d.Detail)
					}
					fmt.Fprintln(stdout)
				}
			}
		}
		out.Files = append(out.Files, cf)
	}
	if *asJSON {
		writeJSON(stdout, out)
	}
	return out.Summary.exit(*strict)
}

func location(f string, p bp.Problem) string {
	switch {
	case p.Line > 0 && p.Column > 0:
		return fmt.Sprintf("%s:%d:%d", f, p.Line, p.Column)
	case p.Line > 0:
		return fmt.Sprintf("%s:%d", f, p.Line)
	}
	return f
}

// checkFolder is where domain versions and plan nodes are read: the files
// checked, and --domain, else the local folder when one is set up (spec
// 12.4).
func checkFolder(flagged string, files []string) *check.Folder {
	roots := []string{}
	if flagged != "" {
		roots = append(roots, flagged)
	} else if cfg, err := config.Load(); err == nil && cfg.Folder != "" {
		if st, err := os.Stat(cfg.Folder); err == nil && st.IsDir() {
			roots = append(roots, cfg.Folder)
		}
	}
	f := check.NewFolder(roots...)
	for _, p := range files {
		f.Add(p)
	}
	return f
}

// expandPaths turns folders into the *.md files under them, leaving out
// dot-directories and domain snapshots, in path order.
func expandPaths(paths []string) ([]string, error) {
	var out []string
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil || !st.IsDir() {
			out = append(out, p) // a missing file is a diagnostic (B001)
			continue
		}
		var found []string
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != p && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ".md") {
				found = append(found, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Strings(found)
		out = append(out, found...)
	}
	return out, nil
}

// checkPath runs the checker on one file.
func checkPath(path string, opt check.Options) checkFile {
	cf := checkFile{File: filepath.ToSlash(path), Diagnostics: []bp.Problem{}}
	raw, err := os.ReadFile(path)
	if err == nil && len(raw) > bp.MaxFile {
		err = bp.ErrTooLarge
	}
	var doc *bp.Document
	if err == nil {
		doc, err = bp.Parse(raw)
	}
	if err != nil {
		msg := err.Error()
		if os.IsNotExist(err) {
			msg = "no such file"
		}
		cf.Diagnostics = append(cf.Diagnostics, bp.NewProblem("B001", 0, msg))
		return cf
	}
	res := check.Document(doc, opt)
	cf.Diagnostics = res.Problems
	for i, t := range doc.Traces() {
		ti := traceInfo{Index: t.Index, Line: t.Line, Section: t.Section, Title: t.Title, Valid: t.Valid(),
			Lanes: t.Lanes, Nodes: len(t.Nodes), Divergences: res.Divergences[i]}
		if ti.Divergences == nil {
			ti.Divergences = []bp.Divergence{}
		}
		cf.Traces = append(cf.Traces, ti)
	}
	return cf
}
