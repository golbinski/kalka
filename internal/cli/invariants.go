package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/rules"
)

// invariantsOutput is `kalka invariants --json` (spec 12.4).
type invariantsOutput struct {
	File string `json:"file"`
	// Domain is the domain version the references resolve against.
	Domain     string      `json:"domain,omitempty"`
	Invariants []check.Row `json:"invariants"`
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
	domain := fs.String("domain", "", "a domain document, or a folder of them, to read domain versions from")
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
	folder := checkFolder(*domain, paths)
	res := check.Document(doc, check.Options{Domains: folder.Tree(), Docs: folder})
	out := invariantsOutput{File: paths[0], Invariants: check.Matrix(doc, res.Context, folder), Diagnostics: []bp.Problem{}}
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
			var g []string
			for _, n := range r.GuardedBy {
				name := n.Node
				if n.Removed {
					name += " (removed)"
				}
				g = append(g, name)
			}
			if r.Was != "" {
				fmt.Fprintf(stdout, "    the domain says: %s\n", r.Was)
			}
			fmt.Fprintf(stdout, "    guarded by: %s\n", orNone(strings.Join(g, ", ")))
			if len(r.Gaps) > 0 {
				fmt.Fprintf(stdout, "    gaps: %s\n", strings.Join(r.Gaps, ", "))
			}
		}
		for _, p := range out.Diagnostics {
			check.PrintProblem(stdout, paths[0], p)
		}
	}
	return n.exit(false)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
