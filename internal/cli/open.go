package cli

// kalka open (spec 14.1), and kalka view, its old spelling.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/daemon"
	"github.com/golbinski/kalka/internal/docfolder"
	"github.com/golbinski/kalka/internal/fsutil"
	"github.com/golbinski/kalka/internal/ghcli"
	"github.com/golbinski/kalka/internal/github"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/plugin"
	"github.com/golbinski/kalka/internal/resolve"
	"github.com/golbinski/kalka/internal/teamlog"
)

// cmdOpen opens whatever kalka can show: the app, a project folder or a
// document from this machine or from GitHub, what a link to the website's page shows, or
// the join screen for an invitation (spec 14.1, 19.7).
func cmdOpen(args []string, stdout, stderr io.Writer) int { return open(false, args, stdout, stderr) }

// cmdView is the old spelling of cmdOpen; without a folder it means this one.
func cmdView(args []string, stdout, stderr io.Writer) int { return open(true, args, stdout, stderr) }

func open(old bool, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("open", flag.ContinueOnError)
	fs.SetOutput(stderr)
	o := shown{}
	fs.BoolVar(&o.print, "print", false, "print the address instead of opening a browser")
	fs.BoolVar(&o.alone, "standalone", false, "serve a folder from this process even when kalka runs")
	fs.IntVar(&o.port, "port", 0, "the loopback port to serve a folder on (default: any free one)")
	rest, err := parseInterspersed(fs, args)
	if err != nil || len(rest) > 1 {
		fmt.Fprintf(stderr, "usage: %s open [<folder>|<document>|<address on GitHub>|<link>] [--print] [--standalone] [--port <n>]\n", name.Binary)
		return exitUsage
	}
	if old {
		now := "open"
		if len(rest) == 0 {
			now, rest = "open .", []string{"."}
		}
		fmt.Fprintf(stderr, "%[1]s view is now %[1]s %[2]s\n", name.Binary, now)
	}
	what := ""
	if len(rest) == 1 {
		what = rest[0]
		// What has that name on this machine goes first.
		if st, err := os.Stat(what); err == nil && st.IsDir() {
			return openDir(what, "", o, stdout, stderr)
		} else if err == nil && st.Mode().IsRegular() {
			return openDocument(what, o, stdout, stderr)
		}
		at, hash, page, err := github.ParsePage(what)
		if !page && github.IsAddress(what) {
			at, err = github.ParseURL(what)
			page = true
		}
		if err != nil {
			fmt.Fprintln(stderr, "open:", err)
			return exitProblems
		}
		if page {
			return openAddress(at, hash, o, stdout, stderr)
		}
	}
	route := ""
	if len(rest) == 1 {
		if _, err := teamlog.ParseJoin(what); errors.Is(err, teamlog.ErrInviteToken) && err != teamlog.ErrInviteToken {
			fmt.Fprintln(stderr, "open:", err) // it says what is wrong with it
			return exitProblems
		} else if err != nil {
			fmt.Fprintf(stderr, "open: %s is not a folder, a document, an address on GitHub or an invitation\n", what)
			return exitProblems
		}
		route = daemon.JoinRoute(what)
	}
	if o.alone || o.port != 0 {
		return notServed(stderr)
	}
	return openApp(route, o.print, stdout, stderr)
}

// notServed refuses the flags for a page of its own where the app answers.
func notServed(stderr io.Writer) int {
	fmt.Fprintln(stderr, "open: --standalone and --port are for a project folder, a document in one or an address on GitHub")
	return exitUsage
}

// shown is how something is opened.
type shown struct {
	// print gives the address instead of opening a browser.
	print bool
	// alone serves a folder from this process although kalka runs.
	alone bool
	port  int
}

// until is done when the person stops the command.
func until() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// openDir shows a folder of this machine, at the document rel in it, "" for
// none.
func openDir(dir, rel string, o shown, stdout, stderr io.Writer) int {
	ctx, stop := until()
	defer stop()
	abs, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	page := ""
	if rel != "" {
		page = docRoute(rel)
	}
	// A running kalka shows it in its own window, beside the teams.
	cfgDir, _ := config.Dir()
	if !o.alone && o.port == 0 && cfgDir != "" {
		ctx, cancel := context.WithTimeout(ctx, startTimeout)
		defer cancel()
		if c := answering(ctx, cfgDir); c != nil {
			route, err := c.OpenProject(ctx, abs)
			if err != nil {
				fmt.Fprintln(stderr, "open:", err)
				return exitProblems
			}
			route += strings.TrimPrefix(page, "#/")
			if !o.print && c.ShowRoute(ctx, route) == nil {
				return exitOK
			}
			return showPage(c.URL()+route, o.print, stdout)
		}
	}
	return serveProject(ctx, daemon.ProjectOptions{Dir: abs, Plugins: installed(cfgDir)}, abs, page, o.port, o.print, stdout, stderr)
}

// docRoute is the page of a document, by its path in its folder. Only what
// ValidRoute lets through stays as it is.
func docRoute(rel string) string {
	return "#/doc/" + strings.ReplaceAll(url.QueryEscape(filepath.ToSlash(rel)), "+", "%20")
}

// openDocument shows a document of this machine: where it belongs when it
// lies in the folder of blueprints, else in the project folder around it.
func openDocument(file string, o shown, stdout, stderr io.Writer) int {
	refuse := func(why string) int {
		fmt.Fprintln(stderr, "open:", file, why)
		return exitProblems
	}
	hidden := func(rel string) bool {
		return slices.ContainsFunc(strings.Split(filepath.ToSlash(rel), "/"), func(n string) bool { return strings.HasPrefix(n, ".") })
	}
	switch ext := strings.ToLower(filepath.Ext(file)); {
	case ext == ".markdown":
		return refuse("is not read by kalka: the name of a document ends in .md")
	case ext != ".md":
		return refuse("is not a Markdown file")
	case hidden(filepath.Base(file)):
		return refuse("is hidden: kalka leaves out names that begin with a dot")
	}
	if cfg, err := config.Load(); err == nil && cfg.Folder != "" {
		if rel, ok := fsutil.Within(cfg.Folder, file); ok {
			if hidden(rel) {
				return refuse("is hidden: kalka leaves out names that begin with a dot")
			}
			if o.alone || o.port != 0 {
				return notServed(stderr)
			}
			return openInApp(docRoute(rel), o.print, stdout, stderr)
		}
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	if !kalkaFile(raw) {
		return refuse("is not a document of kalka: it has no kalka_ key and no typed block")
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	dir := folderAround(abs)
	rel, err := filepath.Rel(dir, abs)
	if err != nil || hidden(rel) {
		// A page over the folder above would not list it.
		dir, rel = filepath.Dir(abs), filepath.Base(abs)
	}
	return openDir(dir, rel, o, stdout, stderr)
}

// folderAround is the project folder to show a document in: the first one
// on the way up that holds what the document names, found as kalka check
// finds it (spec 12.4), else its own.
func folderAround(file string) string {
	own := filepath.Dir(file)
	doc, err := readDocument(file)
	if err != nil {
		return own // its page says what is wrong with it
	}
	f := docfolder.New()
	f.Add(file)
	missing := func() bool { return namesWhatIsNotHere(doc, f) }
	if dir, cut := f.Near(file, missing); dir != "" && !cut && !missing() {
		return dir
	}
	return own
}

// openInApp shows a page of the app, in its window when there is one, and
// starts kalka if it does not run.
func openInApp(route string, print bool, stdout, stderr io.Writer) int {
	if cfgDir, err := config.Dir(); err == nil && !print {
		ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
		defer cancel()
		if c := answering(ctx, cfgDir); c != nil && c.ShowRoute(ctx, route) == nil {
			return exitOK
		}
	}
	return openApp(route, print, stdout, stderr)
}

// openAddress shows a folder of a repository, at hash when there is one.
func openAddress(at github.Address, hash string, o shown, stdout, stderr io.Writer) int {
	ctx, stop := until()
	defer stop()
	tmp, err := os.MkdirTemp("", "kalka-open-")
	if err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	defer os.RemoveAll(tmp)
	return serveAddress(ctx, at, hash, tmp, o.port, o.print, stdout, stderr)
}

// viewer reads from GitHub: with the login of the gh program when there is
// one, so that private repositories work, else as a visitor.
var viewer = func() (c github.Client, signedIn bool) {
	if ghcli.Login(true) == ghcli.LoggedIn {
		return github.Login{}, true
	}
	return github.Visitor{Fetch: github.HTTP}, false
}

// serveAddress serves a folder of a repository, read into tmp. It is not
// kept, and the app does not learn of it. page is the part of the address
// after #, "" for the folder or the file itself.
func serveAddress(ctx context.Context, at github.Address, page, tmp string, port int, print bool, stdout, stderr io.Writer) int {
	failed := func(err error) int {
		if ctx.Err() == nil {
			fmt.Fprintln(stderr, "open:", err)
		}
		return exitProblems
	}
	client, signedIn := viewer()
	dir := filepath.Join(tmp, github.FolderName(at))
	f, err := github.Read(ctx, client, at, dir)
	if err != nil {
		return failed(err)
	}
	src := f.Source()
	o := daemon.ProjectOptions{Dir: dir, Source: &src, Plugins: &github.Lines{Client: client}}
	if signedIn {
		cfgDir, _ := config.Dir()
		if p := installed(cfgDir); p != nil {
			o.Plugins = p
		}
	}
	what := src.Repo
	if src.Path != "" {
		what += ", " + src.Path
	}
	if f.File != "" && page == "" {
		page = docRoute(f.File)
	}
	for _, l := range f.Left {
		fmt.Fprintln(stderr, "open: left out", l)
	}
	if f.Truncated {
		fmt.Fprintln(stderr, "open: GitHub did not list all files of this folder; some plans may be missing")
	}
	return serveProject(ctx, o, what+" at "+src.Commit[:7], page, port, print, stdout, stderr)
}

// installed are the plugins of this machine, or nil.
func installed(cfgDir string) resolve.Plugins {
	if cfgDir == "" {
		return nil
	}
	return &plugin.Host{Dir: filepath.Join(cfgDir, "plugins"), ExeDir: exeDir(), Log: io.Discard}
}

// showPage opens the browser, or prints the address.
func showPage(url string, print bool, stdout io.Writer) int {
	if !print && openBrowser(url) == nil {
		return exitOK
	}
	fmt.Fprintln(stdout, url)
	return exitOK
}

// serveProject serves the page over a folder from this process until ctx
// ends. what names the folder; page is the part of the address after it.
func serveProject(ctx context.Context, o daemon.ProjectOptions, what, page string, port int, print bool, stdout, stderr io.Writer) int {
	o.OpenExternal, o.Log = openBrowser, io.Discard
	o.About = daemon.About{Version: version, WireProtocol: wireProtocol, PluginProtocol: pluginProtocol}
	if o.Source == nil {
		o.ConfigDir, _ = config.Dir()
	}
	p, err := daemon.NewProject(o)
	if err != nil {
		if errors.Is(err, daemon.ErrNoPlans) {
			err = fmt.Errorf("there are no plans of kalka in %s", what)
		}
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	go func() {
		// The address is known once ServeProject took the listener.
		url := "http://" + ln.Addr().String() + "/?token=" + p.Token() + page
		fmt.Fprintf(stderr, "%s: serving %s; stop with Ctrl-C\n", name.Binary, what)
		showPage(url, print, stdout)
	}()
	if err := p.ServeProject(ctx, ln); err != nil {
		fmt.Fprintln(stderr, "open:", err)
		return exitProblems
	}
	return exitOK
}
