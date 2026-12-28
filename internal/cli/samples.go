package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/name"
	"github.com/golbinski/kalka/samples"
)

// cmdSamples unpacks the samples and opens them as a project folder where
// kalka runs (spec 12.1). It needs no setup.
func cmdSamples(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("samples", flag.ContinueOnError)
	fs.SetOutput(stderr)
	view := fs.Bool("view", false, "show them now, in the browser when kalka does not run")
	print := fs.Bool("print", false, "with --view: print the address instead of opening a browser")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return exitUsage
	}
	failed := func(err error) int {
		fmt.Fprintln(stderr, "samples:", err)
		return exitProblems
	}
	cfgDir, err := config.Dir()
	if err != nil {
		return failed(err)
	}
	dir, err := samples.Unpack(cfgDir)
	if err != nil {
		return failed(err)
	}
	if *view {
		return cmdView([]string{dir, "--print=" + strconv.FormatBool(*print)}, stdout, stderr)
	}
	fmt.Fprintf(stdout, "the samples are in %s\n", dir)
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()
	if c := answering(ctx, cfgDir); c != nil {
		if route, err := c.OpenProject(ctx, dir); err == nil {
			_ = c.ShowRoute(ctx, route) // without a window, the switcher has them
			fmt.Fprintln(stdout, "they are open in kalka: choose samples among the project folders")
			return exitOK
		}
	}
	fmt.Fprintf(stdout, "to read them: %s view \"%s\"\n", name.Binary, dir)
	return exitOK
}
