package cli

// kalka view (spec 14.1): the page over a project folder, read only.

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/daemon"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/internal/plugin"
)

func cmdView(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	fs.SetOutput(stderr)
	print := fs.Bool("print", false, "print the address instead of opening a browser")
	alone := fs.Bool("standalone", false, "serve the page from this process even when kalka runs")
	port := fs.Int("port", 0, "the loopback port to serve on (default: any free one)")
	rest, err := parseInterspersed(fs, args)
	if err != nil || len(rest) > 1 {
		fmt.Fprintf(stderr, "usage: %s view [<folder>] [--print] [--standalone] [--port <n>]\n", name.Binary)
		return exitUsage
	}
	dir := "."
	if len(rest) == 1 {
		dir = rest[0]
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitProblems
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "view: %s is not a folder\n", dir)
		return exitProblems
	}
	show := func(url string) int {
		if *print {
			fmt.Fprintln(stdout, url)
			return exitOK
		}
		if err := openBrowser(url); err != nil {
			fmt.Fprintln(stdout, url)
		}
		return exitOK
	}
	// A running kalka serves it, so the app lists it among the projects.
	cfgDir, _ := config.Dir()
	if !*alone && *port == 0 && cfgDir != "" {
		ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
		defer cancel()
		if c := answering(ctx, cfgDir); c != nil {
			url, err := c.OpenProject(ctx, abs)
			if err != nil {
				fmt.Fprintln(stderr, "view:", err)
				return exitProblems
			}
			return show(url)
		}
	}
	o := daemon.ProjectOptions{Dir: abs, OpenExternal: openBrowser, Log: io.Discard,
		About: daemon.About{Version: version, WireProtocol: wireProtocol, PluginProtocol: pluginProtocol}}
	if cfgDir != "" {
		o.ConfigDir = cfgDir
		o.Plugins = &plugin.Host{Dir: filepath.Join(cfgDir, "plugins"), ExeDir: exeDir(), Log: io.Discard}
	}
	p, err := daemon.NewProject(o)
	if err != nil {
		fmt.Fprintln(stderr, "view:", err)
		return exitProblems
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fmt.Fprintln(stderr, "view:", err)
		return exitProblems
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		// The address is known once ServeProject took the listener.
		url := "http://" + ln.Addr().String() + "/?token=" + p.Token()
		fmt.Fprintf(stderr, "%s: serving %s, read only; stop with Ctrl-C\n", name.Binary, abs)
		show(url)
	}()
	if err := p.ServeProject(ctx, ln); err != nil {
		fmt.Fprintln(stderr, "view:", err)
		return exitProblems
	}
	return exitOK
}
