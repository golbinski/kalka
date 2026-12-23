// Command formal runs the Alloy checks of the files of formal/alloy and
// compares each answer with the one the command expects.
//
//	go run ./tools/formal -alloy path/to/alloy.jar [-run regexp] [-j 3] [-limit 10m]
//
// It needs Java 17 or later and the Alloy 6 distribution jar
// (formal/README.md); neither is part of the build or of `make test`.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type command struct {
	kind, name, scope string
	expect            string // SAT or UNSAT
	file              string // the module it stands in
	start, end        int    // where it stands there
}

// A command is `run|check name { … } for <scope> expect 0|1`; the scope and
// the answer may be on a later line.
var (
	commandStart = regexp.MustCompile(`(?m)^(run|check) (\w+) `)
	commandEnd   = regexp.MustCompile(`(?m)^.*\bfor (.*)( expect ([01]))$`)
	answer       = regexp.MustCompile(`^\d+\. (?:run|check)\s+(\w+)\s.*\b(UNSAT|SAT)\b`)
)

func commands(file, src string) ([]command, error) {
	var out []command
	starts := commandStart.FindAllStringSubmatchIndex(src, -1)
	for i, m := range starts {
		end := len(src)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		c := command{file: file, kind: src[m[2]:m[3]], name: src[m[4]:m[5]], expect: "UNSAT"}
		text := src[m[0]:end]
		e := commandEnd.FindStringSubmatchIndex(text)
		if e == nil {
			return nil, fmt.Errorf("%s: no scope with an expected answer", c.name)
		}
		c.scope, c.start, c.end = text[e[2]:e[3]], m[0], m[0]+e[1]
		if text[e[6]:e[7]] == "1" {
			c.expect = "SAT"
		}
		out = append(out, c)
	}
	return out, nil
}

// only returns the source with these commands and no others, each without
// its expected answer.
func only(src string, cs []command) string {
	all, _ := commands("", src)
	var b strings.Builder
	at := 0
	for _, c := range all {
		b.WriteString(src[at:c.start])
		if slices.ContainsFunc(cs, func(k command) bool { return k.name == c.name }) {
			b.WriteString(src[c.start : c.end-len(" expect 0")])
		}
		at = c.end
	}
	b.WriteString(src[at:])
	return b.String()
}

func main() {
	jar := flag.String("alloy", os.Getenv("ALLOY_JAR"), "the Alloy 6 distribution jar")
	java := flag.String("java", "java", "the java program")
	solver := flag.String("solver", "sat4j", "the SAT solver; `minisat` and glucose are faster where they load")
	run := flag.String("run", "", "only the commands whose name matches")
	jobs := flag.Int("j", 3, "how many to run at the same time")
	limit := flag.Duration("limit", 15*time.Minute, "the longest one command may take")
	flag.Parse()
	if err := check(*jar, *java, *solver, *run, *jobs, *limit); err != nil {
		fmt.Fprintln(os.Stderr, "formal:", err)
		os.Exit(1)
	}
}

func check(jar, java, solver, run string, jobs int, limit time.Duration) error {
	if jar == "" {
		return fmt.Errorf("name the Alloy jar with -alloy or ALLOY_JAR (formal/README.md)")
	}
	jar, err := filepath.Abs(jar)
	if err != nil {
		return err
	}
	match, err := regexp.Compile(run)
	if err != nil {
		return err
	}
	src, err := modules()
	if err != nil {
		return err
	}
	var todo []command
	files := slices.Sorted(maps.Keys(src))
	for _, f := range files {
		all, err := commands(f, src[f])
		if err != nil {
			return fmt.Errorf("%s: %v", f, err)
		}
		for _, c := range all {
			if match.MatchString(c.name) {
				todo = append(todo, c)
			}
		}
	}
	if len(todo) == 0 {
		return fmt.Errorf("no command matches %q", run)
	}
	// Java and the parser take longer to start than most commands to
	// answer, so each process runs an equal share of them.
	jobs = min(max(jobs, 1), len(todo))
	shares := make([][]command, jobs)
	for i, c := range todo {
		shares[i%jobs] = append(shares[i%jobs], c)
	}
	r := &runner{java: java, jar: jar, solver: solver, limit: limit, src: src}
	var wg sync.WaitGroup
	for _, share := range shares {
		wg.Go(func() {
			for _, f := range files { // one process reads one file
				r.share(slices.DeleteFunc(slices.Clone(share), func(c command) bool { return c.file != f }))
			}
		})
	}
	wg.Wait()
	fmt.Printf("%d commands, %d not as expected\n", len(todo), r.bad)
	if r.bad > 0 {
		return fmt.Errorf("%d of %d answers are not as expected", r.bad, len(todo))
	}
	return nil
}

// modules reads the files of formal/alloy, by name.
func modules() (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join("formal", "alloy", "*.als"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		out[filepath.Base(f)] = string(b)
	}
	return out, nil
}

type runner struct {
	java, jar, solver string
	src               map[string]string
	limit             time.Duration

	mu  sync.Mutex
	bad int
}

// share runs the commands in one process after another: a new one when a
// command ran out of time.
func (r *runner) share(cs []command) {
	for len(cs) > 0 {
		n, why := r.process(cs)
		if n < len(cs) {
			r.report(cs[n], why, r.limit)
			n++
		}
		cs = cs[n:]
	}
}

// process runs the commands, all of one file, in one process and returns how many answered,
// and why the next one did not.
func (r *runner) process(cs []command) (int, string) {
	dir, err := os.MkdirTemp("", "formal")
	if err != nil {
		return 0, err.Error()
	}
	defer os.RemoveAll(dir)
	if err := r.write(dir, cs); err != nil {
		return 0, err.Error()
	}
	cmd := exec.Command(r.java, "-jar", r.jar, "exec", "-f", "-s", r.solver, "-t", "none",
		"-o", filepath.Join(dir, "out"), "-c", "*", cs[0].file)
	cmd.Dir = dir
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		return 0, err.Error()
	}
	go func() { pw.CloseWithError(cmd.Wait()) }()
	late := make(chan struct{})
	timer := time.AfterFunc(r.limit, func() { close(late); _ = cmd.Process.Kill() })
	defer timer.Stop()

	n, began := 0, time.Now()
	var said []string
	for in := bufio.NewScanner(pr); in.Scan(); {
		m := answer.FindStringSubmatch(in.Text())
		if m == nil || n == len(cs) || m[1] != cs[n].name {
			said = append(said, in.Text())
			continue
		}
		r.report(cs[n], m[2], time.Since(began))
		n, began = n+1, time.Now()
		timer.Reset(r.limit)
	}
	select {
	case <-late:
		return n, "out of time"
	default:
		return n, "no answer: " + strings.Join(said[:min(len(said), 12)], "\n")
	}
}

// write puts the modules into dir, the one of cs with these commands only
// and without their expected answers: those are compared here.
func (r *runner) write(dir string, cs []command) error {
	for f, src := range r.src {
		if f == cs[0].file {
			src = only(src, cs)
		}
		if err := os.WriteFile(filepath.Join(dir, f), []byte(src), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (r *runner) report(c command, got string, took time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	verdict := "ok"
	if got != c.expect {
		verdict = "EXPECTED " + c.expect
		r.bad++
	}
	fmt.Printf("%-5s %-24s %-11s %6.1fs  %s  (for %s)\n", c.kind, c.name, got, took.Seconds(), verdict, c.scope)
}
