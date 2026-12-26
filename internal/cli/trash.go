package cli

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/name"
)

// confirm asks before something that cannot be taken back. Where nobody
// can be asked, --yes has to say it, so that an agent does not do it by
// the way.
func confirm(yes, asJSON bool, question string, stdin io.Reader, stdout, stderr io.Writer) int {
	if yes {
		return exitOK
	}
	f, ok := stdin.(*os.File)
	if asJSON || !ok || !term.IsTerminal(int(f.Fd())) {
		return report(asJSON, stdout, stderr, core.KindNeedsYes, question+" Nobody can be asked here: say --yes")
	}
	fmt.Fprintf(stderr, "%s [y/N] ", question)
	line, _ := bufio.NewReader(f).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return exitOK
	}
	fmt.Fprintln(stderr, "nothing was changed")
	return exitProblems
}

// cmdTrash is `kalka trash` (spec 12, 14.2): what was deleted or replaced,
// and how it comes back.
func cmdTrash(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	sub := ""
	for _, s := range []string{"restore", "delete", "show", "copies"} {
		if isSubcommand(args, s) {
			sub, args = s, args[1:]
			break
		}
	}
	fs := flag.NewFlagSet("trash", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	team, date, yes := new(string), new(string), new(bool)
	switch sub {
	case "":
		team = fs.String("team", "", "only this team (name or hash), or personal")
	case "delete":
		yes = fs.Bool("yes", false, "do not ask")
	case "copies":
		date = fs.String("restore", "", "put the earlier copy with this date back")
	}
	pos, err := parseInterspersed(fs, args)
	if err != nil || len(pos) != map[bool]int{true: 0, false: 1}[sub == ""] {
		fmt.Fprintf(stderr, "usage: %[1]s trash [--team <t>|personal] [--json]\n       %[1]s trash show|restore <id> [--json]\n       %[1]s trash delete <id> [--yes] [--json]\n       %[1]s trash copies <file> [--restore <date>] [--json]\n", name.Binary)
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	fail := func(err error) int { return failWith(*asJSON, stdout, stderr, err) }

	if sub == "" || sub == "show" || sub == "copies" && *date == "" {
		v, code := openViews(*asJSON, stdout, stderr)
		if v == nil {
			return code
		}
		switch sub {
		case "":
			items, err := v.trash(ctx, *team)
			if err != nil {
				return fail(err)
			}
			return printTrash(items, v.live(), *asJSON, stdout)
		case "show":
			t, err := v.trashText(ctx, pos[0])
			if err != nil {
				return fail(err)
			}
			if *asJSON {
				writeJSON(stdout, t)
			} else {
				fmt.Fprint(stdout, t.Text)
			}
			return exitOK
		}
		c, err := v.earlier(ctx, absPath(pos[0]))
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, c)
			return exitOK
		}
		if len(c.Copies) == 0 {
			fmt.Fprintf(stdout, "%s has no earlier copies\n", c.Rel)
			return exitOK
		}
		fmt.Fprintf(stdout, "the text of %s as it was before a change on\n", c.Rel)
		for _, e := range c.Copies {
			fmt.Fprintf(stdout, "  %s  %s\n", e.Date, keptUntil(e.Until))
		}
		fmt.Fprintf(stdout, "`%s trash copies %s --restore <date>` puts one back\n", name.Binary, pos[0])
		return exitOK
	}

	c, code := daemonFor(*asJSON, stdout, stderr)
	if c == nil {
		return code
	}
	switch sub {
	case "copies":
		r, err := c.EarlierRestore(ctx, absPath(pos[0]), *date)
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, r)
			return exitOK
		}
		fmt.Fprintf(stdout, "%s has its text from before %s again; the text it had is an earlier copy now\n", r.Rel, *date)
	case "restore":
		r, err := c.TrashRestore(ctx, pos[0])
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, r)
			return exitOK
		}
		printRestored(r, stdout)
	case "delete":
		t, err := c.TrashText(ctx, pos[0])
		if err != nil {
			return fail(err)
		}
		q := fmt.Sprintf("Delete “%s” for good? It cannot be brought back.", t.Title)
		if t.What == core.TrashTeamFolder {
			q = fmt.Sprintf("Take the team %s off this computer? You stay a member: only an owner can remove you.", t.Title)
		}
		if code := confirm(*yes, *asJSON, q, stdin, stdout, stderr); code != exitOK {
			return code
		}
		if err := c.TrashDelete(ctx, pos[0]); err != nil {
			return fail(err)
		}
		if *asJSON {
			writeJSON(stdout, map[string]string{"deleted": pos[0]})
			return exitOK
		}
		fmt.Fprintf(stdout, "deleted “%s” for good\n", t.Title)
	}
	return exitOK
}

func keptUntil(t time.Time) string {
	if t.IsZero() {
		return "kept until you delete it"
	}
	return "kept until " + t.Local().Format("2006-01-02")
}

// happened says what became of a thing in the Trash, as the page does
// (web/src/Trash.tsx).
func happened(it core.TrashItem) string {
	switch it.What {
	case core.TrashTeam:
		if it.By != "" {
			return "deleted for the team by " + it.By
		}
		return "deleted for the team"
	case core.TrashReplaced:
		return "replaced by a release"
	case core.TrashTeamFolder:
		return "the folder of the team is gone"
	case core.TrashFolder:
		return "the blueprint folder is gone"
	}
	return "deleted from the folder"
}

func printTrash(items []core.TrashItem, live, asJSON bool, stdout io.Writer) int {
	if asJSON {
		writeJSON(stdout, map[string]any{"daemon": live, "trash": items})
		return exitOK
	}
	if len(items) == 0 {
		fmt.Fprintln(stdout, "the Trash is empty")
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, it := range items {
		where := it.Team
		if where == "" && it.What == core.TrashDeleted {
			where = "personal"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", it.ID, it.Title, where, happened(it), it.At.Local().Format("2006-01-02 15:04"), keptUntil(it.Until))
	}
	tw.Flush()
	if len(items) > 0 {
		fmt.Fprintf(stdout, "`%[1]s trash restore <id>` brings one back; `%[1]s trash show <id>` prints its text\n", name.Binary)
	}
	if !live {
		notRunningNote(stdout)
	}
	return exitOK
}

func printRestored(r core.Restored, w io.Writer) {
	switch r.What {
	case core.TrashFolder:
		fmt.Fprintf(w, "restored the folder %s with %d documents\n", r.Title, r.Docs)
	case core.TrashTeamFolder:
		fmt.Fprintf(w, "restored the folder of %s with %d documents\n", r.Title, r.Docs)
	case core.TrashReplaced:
		fmt.Fprintf(w, "put the edits back into %s; they are not released\n", r.Rel)
	default:
		fmt.Fprintf(w, "restored “%s” as %s\n", r.Title, r.Rel)
	}
	if r.NewID {
		fmt.Fprintln(w, "it is a new document: a deleted one cannot come back, so its review log begins again")
	}
	if len(r.Children) > 0 {
		fmt.Fprintf(w, "these still name the deleted one as their parent: %s\n", strings.Join(r.Children, ", "))
	}
	for _, l := range r.Left {
		fmt.Fprintf(w, "could not be written: %s\n", l)
	}
}

func (v *views) trash(ctx context.Context, team string) ([]core.TrashItem, error) {
	if v.c != nil {
		return v.c.Trash(ctx, team)
	}
	return v.n.Trash(team)
}

func (v *views) trashText(ctx context.Context, id string) (core.TrashText, error) {
	if v.c != nil {
		return v.c.TrashText(ctx, id)
	}
	return v.n.TrashText(id)
}

func (v *views) earlier(ctx context.Context, path string) (core.EarlierCopies, error) {
	if v.c != nil {
		return v.c.EarlierCopies(ctx, path)
	}
	return v.n.EarlierCopies(path)
}
