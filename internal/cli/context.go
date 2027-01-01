package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/name"
)

// cmdContext is `kalka context <file>`: the context of a document for an
// agent (spec 6.18): only what its work needs from the plan path and the
// domain path, how current each part is, and what is missing. --full
// prints everything on the paths; --term one term, --prose the prose of one
// domain.
// Like check, it reads files only, and writes nothing.
func cmdContext(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("context", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	domain := fs.String("domain", "", "a document or a folder to read domain versions and plan nodes from (default the local folder)")
	full := fs.Bool("full", false, "every goal, invariant and term on the paths, and all prose of the domains")
	term := fs.String("term", "", "print one term of the domain path or the plan, with the invariants that mention it")
	prose := fs.String("prose", "", "print the prose of one domain on the paths, whatever its size")
	pos, err := parseInterspersed(fs, args)
	alone := 0
	for _, set := range []bool{*full, *term != "", *prose != ""} {
		if set {
			alone++
		}
	}
	if err != nil || len(pos) != 1 || alone > 1 {
		fmt.Fprintf(stderr, "usage: %s context <file> [--full | --term <name> | --prose <domain>] [--domain <file or folder>] [--json]\n", name.Binary)
		return exitUsage
	}
	doc, err := readDocument(pos[0])
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	folder, _ := checkFolder(*domain, pos, pos, true)
	o := check.Options{Domains: folder.Tree(), Docs: folder}
	if *term != "" {
		t, err := check.TermContext(doc, o, *term)
		if err != nil {
			return failWith(*asJSON, stdout, stderr, err)
		}
		if *asJSON {
			writeJSON(stdout, t)
		} else {
			fmt.Fprint(stdout, check.TermMarkdown(t))
		}
		return exitOK
	}
	if *prose != "" {
		p, err := check.ProseContext(doc, o, *prose)
		if err != nil {
			return failWith(*asJSON, stdout, stderr, err)
		}
		if *asJSON {
			writeJSON(stdout, p)
		} else {
			fmt.Fprint(stdout, check.ProseMarkdown(p))
		}
		return exitOK
	}
	c := check.Context(pos[0], doc, o, *full)
	if *asJSON {
		writeJSON(stdout, c)
		return exitOK
	}
	fmt.Fprint(stdout, c.Markdown())
	return exitOK
}

// readDocument reads the file a command was given.
func readDocument(path string) (*bp.Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) > bp.MaxFile {
		return nil, bp.ErrTooLarge
	}
	return bp.Parse(raw)
}

// cmdWhatIf is `kalka what-if <file>`: four questions to ask of the steps
// of the document's traces, with what the plan already says about each
// (docs/what-if.md). It reads files only, writes nothing and judges
// nothing: the exit code is 0 whenever there is something to print.
func cmdWhatIf(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("what-if", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	domain := fs.String("domain", "", "a document or a folder to read domain versions and plan nodes from (default the local folder)")
	step := fs.String("step", "", "ask about this step alone, also one that would be left out")
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintf(stderr, "usage: %s what-if <file> [--step <id>] [--domain <file or folder>] [--json]\n", name.Binary)
		return exitUsage
	}
	doc, err := readDocument(pos[0])
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	folder, _ := checkFolder(*domain, pos, pos, true)
	l, err := check.WhatIf(doc, check.Options{Domains: folder.Tree(), Docs: folder}, *step)
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, l)
		return exitOK
	}
	fmt.Fprint(stdout, l.Markdown())
	return exitOK
}

// cmdTests is `kalka tests <file>`: the least to test, read from the plan
// (docs/tests.md). It reads files as what-if does, writes nothing, and the
// exit code is 0 whenever the file could be read.
func cmdTests(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tests", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	domain := fs.String("domain", "", "a document or a folder to read domain versions and plan nodes from (default the local folder)")
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintf(stderr, "usage: %s tests <file> [--domain <file or folder>] [--json]\n", name.Binary)
		return exitUsage
	}
	doc, err := readDocument(pos[0])
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	folder, _ := checkFolder(*domain, pos, pos, true)
	l := check.Tests(doc, check.Options{Domains: folder.Tree(), Docs: folder})
	if *asJSON {
		writeJSON(stdout, l)
	} else {
		fmt.Fprint(stdout, l.Markdown())
	}
	return exitOK
}

// cmdApprove is `kalka approve <file> [-m <note>] [--incorporates <ids>]`:
// the owner's release of the approved version (spec 6.18). Unreleased
// edits are released first; with none, the latest release is approved.
// It never exports: `kalka export` is its own step.
func cmdApprove(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("approve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	note := fs.String("m", "", "a note: on the release when there are unreleased edits, else on the approval")
	inc := fs.String("incorporates", "", "comma-separated ids of the deviations the release incorporates")
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintf(stderr, "usage: %s approve <file> [-m <note>] [--incorporates <id>,...] [--json]\n", name.Binary)
		return exitUsage
	}
	var ids []string
	for _, x := range strings.Split(*inc, ",") {
		if x = strings.TrimSpace(x); x != "" {
			ids = append(ids, x)
		}
	}
	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, err := c.Approve(ctx, absPath(pos[0]), *note, ids)
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, r)
		return exitOK
	}
	switch {
	case !r.Changed:
		fmt.Fprintf(stdout, "%s is %s already; nothing to do\n", pos[0], r.State)
	case r.Released:
		fmt.Fprintf(stdout, "released and approved version %d of %s; it replicates to the members of %s\n", r.Version, pos[0], r.Team)
	default:
		fmt.Fprintf(stdout, "approved version %d of %s; it replicates to the members of %s\n", r.Version, pos[0], r.Team)
	}
	printProposed(stdout, r.Proposed)
	return exitOK
}
