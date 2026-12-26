package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/rules"
)

// invariantsOutput is `kalka invariants --json` (spec 12.4).
type invariantsOutput struct {
	File string `json:"file"`
	// Domain is the domain version the references resolve against.
	Domain     string      `json:"domain,omitempty"`
	Invariants []check.Row `json:"invariants"`
	// PlansRead is false when no folder was read that would hold other
	// plans: guarded_by then lists only this document's own steps.
	PlansRead bool `json:"plans_read"`
	// PlansIn is the folder the other plans were read from when nobody named
	// one: there may be more elsewhere.
	PlansIn string `json:"plans_in,omitempty"`
	// Diagnostics are check's invariant rules (I…) and domain-not-here when the
	// domain version is not here.
	Diagnostics []bp.Problem `json:"diagnostics"`
}

// cmdInvariants prints a document's invariants matrix; it exits as check
// does on the invariant diagnostics.
func cmdInvariants(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("invariants", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	domain := fs.String("domain", "", "a folder to read domain versions from, and the plans whose steps guard an invariant (default the local folder)")
	paths, err := parseInterspersed(fs, args)
	if err != nil {
		return checkUsage
	}
	if len(paths) != 1 {
		fmt.Fprintln(stderr, "invariants: name one file")
		return checkUsage
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		fmt.Fprintln(stderr, "invariants:", err)
		return checkErrors
	}
	doc, err := bp.Parse(data)
	if err != nil {
		fmt.Fprintf(stderr, "invariants: %s: %v\n", paths[0], err)
		return checkErrors
	}
	folder, _ := checkFolder(*domain, paths, paths, true)
	res := check.Document(doc, check.Options{Domains: folder.Tree(), Docs: folder})
	guards := check.FindGuards(folder.Tree(), folder)
	out := invariantsOutput{File: paths[0], Invariants: check.Matrix(doc, res.Context, folder), PlansRead: guards.Read(), PlansIn: folder.Part(), Diagnostics: []bp.Problem{}}
	guards.AddGuards(out.Invariants, doc)
	if res.Context.Nodes() > 0 {
		out.Domain = res.Glossary.Ref
	}
	var n counts
	for _, p := range res.Problems {
		if !p.Is(rules.Invariants) {
			continue
		}
		out.Diagnostics = append(out.Diagnostics, p)
		n.add(p)
	}
	if *asJSON {
		writeJSON(stdout, out)
	} else {
		part := out.PlansIn
		if !check.Guardable(doc) {
			part = ""
		}
		if len(out.Invariants) == 0 {
			fmt.Fprintf(stdout, "%s: no invariants\n", paths[0])
		}
		for _, r := range out.Invariants {
			st := r.Statement
			if !r.Resolved {
				st = "(not found in " + orNone(out.Domain) + ")"
			}
			fmt.Fprintf(stdout, "%s", r.Ref)
			if r.Kind != "" && r.Kind != bp.ItemLocal {
				fmt.Fprintf(stdout, " [%s for %s]", r.Kind, r.For)
			}
			fmt.Fprintf(stdout, "  %s\n", st)
			if r.Was != "" {
				fmt.Fprintf(stdout, "    the domain says: %s\n", r.Was)
			}
			printGuards(stdout, r, *domain, out.PlansRead || !check.Guardable(doc), part)
			if len(r.Gaps) > 0 {
				fmt.Fprintf(stdout, "    gaps: %s: no step of this plan guards it\n", strings.Join(r.Gaps, ", "))
			}
		}
		for _, p := range out.Diagnostics {
			check.PrintProblem(stdout, paths[0], p)
		}
	}
	return n.exit(false)
}

// printGuards lists the steps that guard an invariant: on one line when the
// document's own are all there are, else by plan. read says that the plans
// that could guard it were read, and part which folder when only that was.
func printGuards(w io.Writer, r check.Row, folder string, read bool, part string) {
	mark := func(g check.Guard) string {
		if g.Removed {
			return g.Node + " (removed)"
		}
		return g.Node
	}
	var own []string
	for _, g := range r.GuardedBy {
		if g.Doc == "" {
			own = append(own, mark(g))
		}
	}
	switch {
	case len(own) < len(r.GuardedBy):
	case len(own) > 0:
		fmt.Fprintf(w, "    guarded by: %s\n", strings.Join(own, ", "))
		return
	case !read:
		fmt.Fprintln(w, "    guarded by: no step here; other plans were not read, name their folder with --domain")
		return
	case part != "":
		fmt.Fprintf(w, "    guarded by: no step in %s; plans elsewhere were not read, name their folder with --domain\n", part)
		return
	default:
		fmt.Fprintln(w, "    guarded by: none")
		return
	}
	fmt.Fprintln(w, "    guarded by:")
	last := ""
	for _, g := range r.GuardedBy {
		head := fileIn(folder, g.Doc)
		if g.Doc == "" {
			head = "this document"
		}
		if g.In != "" {
			head += ", " + g.In
		}
		if g.Pinned != "" {
			head += " (" + g.Pinned + ")"
		}
		if head != last {
			fmt.Fprintf(w, "      %s\n", head)
			last = head
		}
		fmt.Fprintf(w, "        %s  %s\n", mark(g), g.Text)
	}
}

// fileIn is a plan's file as the folder it was read from names it.
func fileIn(folder, file string) string {
	if folder == "" {
		if cfg, err := config.Load(); err == nil {
			folder = cfg.Folder
		}
	}
	a, err := filepath.Abs(folder)
	b, err2 := filepath.Abs(file)
	if err != nil || err2 != nil || folder == "" {
		return file
	}
	rel, err := filepath.Rel(a, b)
	if err != nil || strings.HasPrefix(rel, "..") {
		return file
	}
	return filepath.ToSlash(rel)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
