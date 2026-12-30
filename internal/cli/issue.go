package cli

// kalka export, archive, implemented and link (spec 6.8, 6.21, 10.5, 12.1).

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/daemon"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/plugin"
)

// cmdExport is `kalka export <file>`: the released version goes to the
// issue kalka_issue names, through the plugin for its scheme, and a
// signed exported entry records it.
func cmdExport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintf(stderr, "usage: %s export <file> [--json]\n", name.Binary)
		return exitUsage
	}
	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	// The plugin may take up to its export timeout; leave room around it.
	ctx, cancel := context.WithTimeout(context.Background(), plugin.ExportTimeout+30*time.Second)
	defer cancel()
	res, err := c.Export(ctx, absPath(pos[0]))
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, res)
		return exitOK
	}
	verb := "exported"
	if res.Updated {
		verb = "exported again, replacing the earlier export:"
	}
	fmt.Fprintf(stdout, "%s v%d %s %s\n", pos[0], res.Version, verb, res.Issue)
	if res.Approved {
		fmt.Fprintf(stdout, "v%d is the approved version\n", res.Version)
	} else if res.Approval != "" {
		fmt.Fprintf(stdout, "v%d is not approved (%s)\n", res.Version, res.Approval)
	}
	if res.URL != "" {
		fmt.Fprintln(stdout, res.URL)
	}
	return exitOK
}

// cmdArchive is `kalka archive <file> [--undo]`.
func cmdArchive(args []string, stdout, stderr io.Writer) int {
	return setOwnKey("archive", "archived", "unarchive", (*daemon.Client).Archive,
		"%s is archived; lists hide it unless you show archived documents\n", "%s is no longer archived\n", args, stdout, stderr)
}

// cmdImplemented is `kalka implemented <file> [--undo]`: the owner says that
// an approved plan is built (spec 6.8), and `kalka implemented <domain> --plan
// <blueprint> [--undo]`: a domain's owner says it for a plan whose owner
// cannot tell the domain (6.21).
func cmdImplemented(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("implemented", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	undo := fs.Bool("undo", false, "take the mark away")
	when := fs.String("when-done", "", "have kalka mark it when its ticket is done: on or off")
	later := fs.Bool("not-now", false, "put off what its ticket asks, until the ticket changes")
	plan := fs.String("plan", "", "say it for this plan, as the owner of the domain named")
	pos, err := parseInterspersed(fs, args)
	ways := 0
	for _, set := range []bool{*undo || *plan != "", *when != "", *later} {
		if set {
			ways++
		}
	}
	if err != nil || len(pos) != 1 || ways > 1 || *when != "" && *when != "on" && *when != "off" {
		fmt.Fprintf(stderr, "usage: %[1]s implemented <file> [--undo | --when-done on|off | --not-now] [--json]\n       %[1]s implemented <domain> --plan <blueprint> [--undo] [--json]\n", name.Binary)
		return exitUsage
	}
	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if *plan != "" {
		if err := c.ImplementedFor(ctx, heldPath(pos[0]), heldPath(*plan), !*undo); err != nil {
			return failWith(*asJSON, stdout, stderr, err)
		}
		if *asJSON {
			writeJSON(stdout, map[string]any{"domain": pos[0], "plan": *plan, "implemented": !*undo})
			return exitOK
		}
		if *undo {
			fmt.Fprintf(stdout, "in %s, the items of %s are pending implementation again\n", pos[0], *plan)
		} else {
			fmt.Fprintf(stdout, "in %s, the items of %s are implemented\n", pos[0], *plan)
		}
		return exitOK
	}
	path := absPath(pos[0])
	if *when != "" || *later {
		out, said := map[string]any{"path": path, "not_now": true}, pos[0]+": its ticket is asked about again when it changes"
		if *later {
			err = c.TicketLater(ctx, path)
		} else {
			on := *when == "on"
			err = c.OrderMark(ctx, path, on)
			out, said = map[string]any{"path": path, "when_done": on}, "kalka marks "+pos[0]+" as implemented when its ticket is done"
			if !on {
				said = "kalka asks before it marks " + pos[0] + " as implemented"
			}
		}
		if err != nil {
			return failWith(*asJSON, stdout, stderr, err)
		}
		if *asJSON {
			writeJSON(stdout, out)
			return exitOK
		}
		fmt.Fprintln(stdout, said)
		return exitOK
	}
	told, err := c.Implement(ctx, path, !*undo)
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, map[string]any{"path": path, "implemented": !*undo, "domains": told})
		return exitOK
	}
	if *undo {
		fmt.Fprintf(stdout, "%s is no longer marked as implemented\n", pos[0])
	} else {
		fmt.Fprintf(stdout, "%s is marked as implemented; it stands under Implemented\n", pos[0])
	}
	printProposed(stdout, told)
	return exitOK
}

// heldPath is a file's absolute path, or the argument as it is: a domain's
// name, a document's id.
func heldPath(arg string) string {
	if _, err := os.Stat(arg); err == nil {
		return absPath(arg)
	}
	return arg
}

// cmdLink is `kalka link <domain> <item> --plan <blueprint>`, or --none: the
// domain's owner says which plan an item changed by hand belongs to.
func cmdLink(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("link", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	plan := fs.String("plan", "", "the approved blueprint the item belongs to")
	none := fs.Bool("none", false, "the item belongs to no plan")
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 2 || (*plan != "") == *none {
		fmt.Fprintf(stderr, "usage: %s link <domain> <item> --plan <blueprint> [--json]\n       %s link <domain> <item> --none [--json]\n", name.Binary, name.Binary)
		return exitUsage
	}
	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, err := c.Link(ctx, heldPath(pos[0]), pos[1], heldPath(*plan))
	if err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, r)
		return exitOK
	}
	if *none {
		fmt.Fprintf(stdout, "%s belongs to no plan\n", r.Item)
	} else {
		fmt.Fprintf(stdout, "%s belongs to “%s” (%s)\n", r.Item, r.Plan, map[string]string{bp.CaseNew: "new", bp.CaseChange: "changed", bp.CaseRetire: "retired"}[r.Case])
	}
	return exitOK
}

func setOwnKey(cmd, key, undoes string, set func(*daemon.Client, context.Context, string, bool) error, on, off string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	undo := fs.Bool("undo", false, undoes)
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintf(stderr, "usage: %s %s <file> [--undo] [--json]\n", name.Binary, cmd)
		return exitUsage
	}
	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	path := absPath(pos[0])
	if err := set(c, ctx, path, !*undo); err != nil {
		return failWith(*asJSON, stdout, stderr, err)
	}
	if *asJSON {
		writeJSON(stdout, map[string]any{"path": path, key: !*undo})
		return exitOK
	}
	if *undo {
		on = off
	}
	fmt.Fprintf(stdout, on, pos[0])
	return exitOK
}
