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
	// Retired are the items the domain has no more, while the plan that
	// retired them is not implemented.
	Retired []check.Retired `json:"retired,omitempty"`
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
	standings := check.NewStandings(folder.Tree(), folder)
	res := check.Document(doc, check.Options{Domains: folder.Tree(), Docs: folder, Items: standings})
	guards := standings.Guards()
	out := invariantsOutput{File: paths[0], Invariants: check.Matrix(doc, res.Context, folder), PlansRead: guards.Read(), PlansIn: folder.Part(), Diagnostics: []bp.Problem{}}
	guards.AddGuards(out.Invariants, doc)
	standings.AddStanding(out.Invariants, doc, res.Context, 0)
	out.Retired = standings.Retired(doc, 0)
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
			printStanding(stdout, r.Standing, *domain)
			printWouldBe(stdout, r.WouldBe, *domain)
			printGuards(stdout, r, *domain, out.PlansRead || !check.Guardable(doc), part)
			if len(r.Gaps) > 0 {
				fmt.Fprintf(stdout, "    gaps: %s: no step of this plan guards it\n", strings.Join(r.Gaps, ", "))
			}
		}
		for _, r := range out.Retired {
			fmt.Fprintf(stdout, "%s\n    %s\n", r.Name, r.Pending.Text())
		}
		for _, p := range out.Diagnostics {
			check.PrintProblem(stdout, paths[0], p)
		}
	}
	return n.exit(false)
}

// printStanding says whether an item is built, and which plans it comes from.
func printStanding(w io.Writer, s check.Standing, folder string) {
	if s.Pending != nil {
		fmt.Fprintf(w, "    %s\n", s.Pending.Text())
	}
	if len(s.From) == 0 {
		return
	}
	fmt.Fprintln(w, "    from:")
	for _, o := range s.From {
		fmt.Fprintf(w, "      %s\n", originText(o, folder))
	}
}

// printWouldBe lists the open plans that want something else of an item.
func printWouldBe(w io.Writer, b check.WouldBe, folder string) {
	list := func(head string, ps []check.Planned) {
		if len(ps) > 0 {
			fmt.Fprintf(w, "    %s:\n", head)
		}
		for _, p := range ps {
			file := p.Title
			if p.Doc != "" {
				file = fileIn(folder, p.Doc)
			}
			fmt.Fprintf(w, "      %s\n", file)
			if p.Text != "" {
				fmt.Fprintf(w, "        %s\n", p.Text)
			}
		}
	}
	list("would be changed by", b.Changed)
	list("would be retired by", b.Retired)
}

// originText is one plan an item comes from: what it did, its title, whether it
// is built and where it is held.
func originText(o check.Origin, folder string) string {
	did := map[string]string{bp.CaseNew: "brought by ", bp.CaseChange: "changed by ", bp.CaseRetire: "retired by "}[o.Case]
	t := did + o.Name()
	switch {
	case o.Linked && o.Case == bp.CaseNew:
		t += ", added at the adoption"
	case o.Linked:
		t += ", by hand at the adoption"
	}
	if len(o.Implemented) >= 10 {
		t += ", implemented " + o.Implemented[:10]
	} else {
		t += ", not implemented"
	}
	if o.Doc != "" {
		t += " (" + fileIn(folder, o.Doc) + ")"
	}
	return t
}

// printGuards lists the steps that guard an invariant: on one line when the
// document's own are all there are, else by plan; then those of implemented
// plans, which guarded it when they were built. read says that the plans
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
		fmt.Fprintln(w, "    guarded by:")
		printSteps(w, r.GuardedBy, folder, mark)
	case len(own) > 0:
		fmt.Fprintf(w, "    guarded by: %s\n", strings.Join(own, ", "))
	case len(r.GuardedWhenBuiltBy) > 0:
	case !read:
		fmt.Fprintln(w, "    guarded by: no step here; other plans were not read, name their folder with --domain")
	case part != "":
		fmt.Fprintf(w, "    guarded by: no step in %s; plans elsewhere were not read, name their folder with --domain\n", part)
	default:
		fmt.Fprintln(w, "    guarded by: none")
	}
	if len(r.GuardedWhenBuiltBy) > 0 {
		fmt.Fprintln(w, "    guarded when built by:")
		printSteps(w, r.GuardedWhenBuiltBy, folder, mark)
	}
}

// printSteps lists guarding steps, plan by plan.
func printSteps(w io.Writer, steps []check.Guard, folder string, mark func(check.Guard) string) {
	last := ""
	for _, g := range steps {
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
