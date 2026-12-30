package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/doctor"
	"github.com/golbinski/kalka/internal/rules"
)

var updateCheck = flag.Bool("update-check", false, "rewrite testdata/check/check.golden.json")

var corpus = filepath.Join("..", "..", "testdata", "check", "corpus")

// The --json output of the corpus is the golden file, byte for byte, and
// the same on every run (spec 6.17).
//
// kalka: kalka.language#same-answer
func TestCheckGolden(t *testing.T) {
	golden := filepath.Join("..", "..", "testdata", "check", "check.golden.json")
	args := []string{"check", "--json", "--domain", corpus, corpus}
	code, out, errs := runCLI(args...)
	if code != checkErrors {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if _, again, _ := runCLI(args...); again != out {
		t.Fatal("two runs differ")
	}
	if *updateCheck {
		os.WriteFile(golden, []byte(out), 0o644)
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update-check to create)", err)
	}
	if string(want) != out {
		t.Fatalf("output differs from %s; run with -update-check and review the diff\n%s", golden, out)
	}
	var res checkOutput
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Kalka == "" {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestCheckExitCodesByFile(t *testing.T) {
	f := func(name string) string { return filepath.Join(corpus, name) }
	cases := []struct {
		args []string
		want int
	}{
		{[]string{f("clean.md")}, checkClean},
		{[]string{f("missing-domain.md"), "--domain", corpus}, checkClean},
		{[]string{f("errors.md")}, checkErrors},
		{[]string{f("warnings.md")}, checkWarnings},
		{[]string{f("warnings.md"), "--strict"}, checkErrors},
		{[]string{f("clean.md"), f("warnings.md")}, checkWarnings},
		{[]string{filepath.Join(t.TempDir(), "missing.md")}, checkErrors}, // file-unreadable
		{[]string{}, checkUsage},
		{[]string{f("clean.md"), "--rules", "v2"}, checkUsage},
		{[]string{f("clean.md"), "--bogus"}, checkUsage},
		{[]string{"--explain", "X999"}, checkUsage},
	}
	for _, c := range cases {
		code, out, errs := runCLI(append([]string{"check"}, c.args...)...)
		if code != c.want {
			t.Errorf("check %v: exit %d, want %d\n%s%s", c.args, code, c.want, out, errs)
		}
	}
}

// alone is a copy of the file in a folder of its own.
func alone(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(t.TempDir(), filepath.Base(path))
	if err := os.WriteFile(to, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return to
}

// Without --domain, with no folder set up and nothing beside the file, the
// domain rules say they could not check.
func TestCheckWithoutDomain(t *testing.T) {
	_, out, _ := runCLI("check", "--verbose", alone(t, filepath.Join(corpus, "typed.md")))
	if !strings.Contains(out, ": domain-not-here (") || !strings.Contains(out, "no document of domain lending/loans") {
		t.Fatalf("%s", out)
	}
}

// --explain answers for every rule, in text and JSON.
func TestCheckExplainEveryRule(t *testing.T) {
	for _, r := range rules.All() {
		code, out, errs := runCLI("check", "--explain", r.ID)
		if code != checkClean || !strings.HasPrefix(out, r.Name+" ("+r.ID+"), "+string(r.Severity)) || !strings.Contains(out, "Wrong:") {
			t.Errorf("%s: %d %q %q", r.Name, code, out, errs)
		}
	}
	code, out, _ := runCLI("check", "--explain", "model04", "--json")
	var r rules.Rule
	if err := json.Unmarshal([]byte(out), &r); code != checkClean || err != nil || r.Name != "unknown-step" || r.Why == "" {
		t.Fatalf("json: %d %v %s", code, err, out)
	}
}

// --explain takes a name or an id in any letter case, and the classes of a
// trace's divergences; for anything else it suggests what is near.
func TestCheckExplainNames(t *testing.T) {
	_, want, _ := runCLI("check", "--explain", "unknown-step")
	if !strings.HasPrefix(want, "unknown-step (MODEL04), error\n") {
		t.Fatalf("%q", want)
	}
	for _, s := range []string{"MODEL04", "model04", "Unknown-Step"} {
		if code, out, _ := runCLI("check", "--explain", s); code != checkClean || out != want {
			t.Errorf("%s: %d %q", s, code, out)
		}
	}
	for _, c := range bp.Classes {
		code, out, errs := runCLI("check", "--explain", c.Name)
		if code != checkClean || !strings.HasPrefix(out, c.Name+", a divergence of a trace\n") || strings.Count(out, "\n") != 3 {
			t.Errorf("%s: %d %q %q", c.Name, code, out, errs)
		}
	}
	if _, out, _ := runCLI("check", "--explain", "dropped", "--json"); !strings.Contains(out, `"name": "dropped"`) && !strings.Contains(out, `"name":"dropped"`) {
		t.Errorf("json: %s", out)
	}
	for s, hint := range map[string]string{
		"unkown-step":    "did you mean unknown-step?",
		"droped":         "did you mean dropped?",
		"cycle":          "did you mean next-cycle or goal-cycle or parent-cycle?",
		"entirely-other": "such as unknown-step or MODEL04",
	} {
		if code, _, errs := runCLI("check", "--explain", s); code != checkUsage || !strings.Contains(errs, hint) {
			t.Errorf("%s: %d %q", s, code, errs)
		}
	}
}

// A folder is searched for *.md, without dot-directories (where the
// released versions are kept, spec 6.19).
func TestCheckFolders(t *testing.T) {
	_, out, _ := runCLI("check", "--json", "--domain", corpus, corpus)
	var res checkOutput
	json.Unmarshal([]byte(out), &res)
	var names []string
	for _, f := range res.Files {
		names = append(names, filepath.Base(f.File))
	}
	if got := strings.Join(names, " "); got != "clean.md errors.md lending-loans-domain.md lending-loans-domain@v1.md missing-domain.md typed.md warnings.md" {
		t.Fatalf("files %s", got)
	}
}

// kalka invariants prints the matrix and exits on the invariant
// diagnostics as check does (spec 12.4).
func TestInvariantsCommand(t *testing.T) {
	lending := filepath.Join("..", "..", "samples", "lending")
	code, out, _ := runCLI("invariants", "--json", "--domain", filepath.Join(lending, "loans-domain.md"), filepath.Join(lending, "online-renewals.md"))
	var res invariantsOutput
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != checkWarnings {
		t.Fatalf("%d %v %s", code, err, out)
	}
	var rows []string
	for _, r := range res.Invariants {
		rows = append(rows, r.Ref+"/"+strings.Join(r.Gaps, ","))
	}
	if got := strings.Join(rows, " "); got != "N1/ N2/unguarded N3/ loans#I2/ loans#I3/" || res.Domain != "lending/loans@v1" {
		t.Errorf("rows %s, domain %q", got, res.Domain)
	}
	// Without the domain version the references cannot resolve: domain-not-here.
	code, out, _ = runCLI("invariants", alone(t, filepath.Join(lending, "online-renewals.md")))
	if code != checkWarnings || !strings.Contains(out, ": domain-not-here (") || !strings.Contains(out, "not found") {
		t.Errorf("without domain: %d\n%s", code, out)
	}
	if code, _, _ := runCLI("invariants"); code != checkUsage {
		t.Errorf("no file: %d", code)
	}
}

// kalka doctor prints each check with its fix and exits 0, 2 or 1 (spec
// 12.5); the probes are fakes, so nothing real is read.
func TestDoctorCommand(t *testing.T) {
	old := doctorProbes
	defer func() { doctorProbes = old }()
	probes := doctor.Probes{
		Config: func() (doctor.Config, error) { return doctor.Config{Email: "ida@library.example", Folder: "/f"}, nil },
		Daemon: func(context.Context) doctor.DaemonState { return doctor.DaemonState{} },
		Folder: func(string) error { return nil },
	}
	doctorProbes = func(string) doctor.Probes { return probes }
	code, out, _ := runCLI("doctor")
	if code != 2 || !strings.Contains(out, "warn  daemon") || !strings.Contains(out, "fix: run `kalka`") {
		t.Fatalf("%d\n%s", code, out)
	}
	probes.Folder = func(string) error { return errors.New("not writable") }
	code, out, _ = runCLI("doctor", "--json")
	var r doctor.Report
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != 1 || r.Summary.Fail != 1 {
		t.Fatalf("%d %v\n%s", code, err, out)
	}
	probes.Daemon = func(context.Context) doctor.DaemonState { return doctor.DaemonState{Running: true} }
	probes.Folder = func(string) error { return nil }
	if code, _, _ := runCLI("doctor"); code != 0 {
		t.Fatalf("healthy: %d", code)
	}
	if code, _, _ := runCLI("doctor", "extra"); code != checkUsage {
		t.Fatalf("usage: %d", code)
	}
}

// kalka_issue and kalka_archived are checked without plugins (spec 6.17).
func TestCheckIssueRules(t *testing.T) {
	dir := t.TempDir()
	write := func(name, fm string) string {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte("---\n"+fm+"\n---\n# Redelivery\n\n## Plan\n\nA second attempt.\n"), 0o644)
		return p
	}
	cases := []struct {
		fm   string
		want int
		rule string
	}{
		{"kalka_issue: jira:DEV-123", checkClean, ""},
		{"kalka_issue: DEV-123", checkWarnings, "issue-invalid"},
		{"kalka_issue: tracker:DEV-123", checkClean, "issue-plugin-unknown"},
		{"kalka_archived: yes", checkWarnings, "archive-time-invalid"},
	}
	for i, c := range cases {
		p := write(fmt.Sprintf("b%d.md", i), c.fm)
		code, out, errs := runCLI("check", "--json", p)
		if code != c.want {
			t.Errorf("%s: exit %d, want %d (%s)", c.fm, code, c.want, errs)
		}
		if c.rule != "" && !strings.Contains(out, `"rule": "`+c.rule+`"`) && !strings.Contains(out, `"rule":"`+c.rule+`"`) {
			t.Errorf("%s: no %s in %s", c.fm, c.rule, out)
		}
		if _, again, _ := runCLI("check", "--json", p); again != out {
			t.Errorf("%s: two runs differ", c.fm)
		}
	}
}

// A step that changes a term and skips the invariant about it is listed
// with the other divergences, without --verbose, never as a diagnostic: the
// exit code says there is no problem.
func TestCheckUnguardedChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.md")
	body := "# Returns\n\n## Plan\n\n```glossary\nterm loan: One copy lent to one member\n```\n\n" +
		"```invariants\ninvariant I1: A loan ends once\n```\n\n" +
		"```trace\nlane code\nstep C1: Close\n  changes loan\n  next C2\nstep C2: Log\n  guards I1\n```\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runCLI("check", path)
	if code != checkClean || !strings.Contains(out, "plan.md:15: divergence: step C1: unguarded-change loan: add guards I1?\n  I1: ") {
		t.Fatalf("%d %s%s", code, out, errs)
	}
	_, out, _ = runCLI("check", "--json", path)
	var res checkOutput
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if d := res.Files[0].Traces[0].Divergences; len(d) != 1 || d[0].Class != "unguarded-change" || strings.Join(d[0].Names, " ") != "I1 loan" || d[0].Statement == "" {
		t.Fatalf("%+v", d)
	}
}

// A condition that nothing makes true is a question, and no fault; said at
// the start it is none.
//
// kalka: kalka.language#assumption-is-said
func TestCheckAssumed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.md")
	body := "# Hand over\n\n```trace\nlane code\n\nstep A1: A call is handed over to the connection\n  next A2\n" +
		"step A2: A goodbye takes the connection off the list\n  next A3\nstep A3: The call runs on\n  requires held: the call holds the connection\n```\n"
	for text, want := range map[string]string{
		body: "plan.md:10: question: step A3: assumed held: no step of lane code makes it true\n",
		strings.Replace(body, "  next A2\n", "  next A2\n  requires held\n", 1): "",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errs := runCLI("check", path)
		if code != checkClean || strings.TrimPrefix(out, filepath.Dir(path)+string(filepath.Separator)) != want {
			t.Errorf("%d: %s%s, want %s", code, out, errs, want)
		}
	}
}

// A step carried out by several steps is listed only with --verbose, and a
// route without a goal is a question.
func TestCheckExpandedAndQuestion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.md")
	body := "# Returns\n\n## Goals\n\n```goals\ngoal G1: The next member learns that a copy waits\n```\n\n" +
		"## Plan\n\n```trace\nlane business\nstep B1: Return a copy\n  next B2: someone waits\n  next B3: nobody waits\n" +
		"step B2: Tell the queue head\n  realizes G1\nstep B3: Shelve the copy\nlane code\nstep C1: Record the return\n  realizes B1\n  next C2\n" +
		"step C2: Close the loan\n  realizes B1\n  next C3: queued\n  next C4: not queued\nstep C3: Send the mail\n  realizes B2\nstep C4: Mark the copy available\n  realizes B3\n```\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	const question = "question: step B3: partly-reached: B1 → B3 ends without a goal\n"
	const expanded = "divergence: step B1: expanded: realized by C1 and C2\n"
	_, out, errs := runCLI("check", path)
	if !strings.Contains(out, question) || strings.Contains(out, "expanded") {
		t.Errorf("%s%s", out, errs)
	}
	_, out, errs = runCLI("check", "--verbose", path)
	if !strings.Contains(out, question) || !strings.Contains(out, expanded) {
		t.Errorf("--verbose: %s%s", out, errs)
	}
	_, out, _ = runCLI("check", "--json", path)
	if !strings.Contains(out, `"expanded"`) {
		t.Errorf("--json: %s", out)
	}
}

// The last line, on standard error, says what was checked and counts what
// was printed (spec 12.4). It is never on standard output.
func TestCheckClosingLine(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) string {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	goals := func(more string) string {
		return "# Holds\n\n```goals\ngoal G1: The next member learns that a copy waits\n" + more + "```\n"
	}
	trace := func(more string) string {
		return "\n```trace\nlane business\nstep B1: Return a copy\n  next B2: someone waits\n  next B3: nobody waits\nstep B2: Tell the queue head\n  realizes G1\n" +
			"step B3: Shelve the copy\nlane code\nstep C1: Return it\n  realizes B1\n  next C2\nstep C2: Tell and shelve\n  realizes B2\n  realizes B3\n" + more + "```\n"
	}
	fine := put("fine/plan.md", goals(""))
	put("plain/a.md", "# A\n")
	put("plain/b.md", "# B\n\n````markdown\n```goals\ngoal G1: An example\n```\n````\n")
	put("empty/notes.txt", "x")
	put("all/a.md", goals(""))
	put("all/b.md", goals("goal G2\n"))
	put("all/c.md", goals("  colour red\n")+trace("step C3: Print a label\n"))
	missing := filepath.Join(dir, "missing.md")
	at := func(name string) string { return filepath.Join(dir, name) }
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{fine}, checkClean, "1 file checked: no problems\n"},
		{[]string{at("plain")}, checkClean, "2 files checked: none has a kalka key or block\n"},
		{[]string{at("plain"), fine}, checkClean, "3 files checked: no problems\n"},
		{[]string{at("empty")}, checkClean, "No Markdown files in " + at("empty") + ": nothing was checked\n"},
		{[]string{missing}, checkErrors, ""},
		{[]string{fine, missing}, checkErrors, "1 file checked: 1 blocking\n"},
		{[]string{"--json", fine}, checkClean, ""},
		{[]string{"--explain", "dropped"}, checkClean, ""},
	}
	for _, c := range cases {
		code, out, errs := runCLI(append([]string{"check"}, c.args...)...)
		if code != c.code || errs != c.want || strings.Contains(out, " checked") {
			t.Errorf("check %v: exit %d, %q, want %d, %q\n%s", c.args, code, errs, c.code, c.want, out)
		}
	}
	// Each printed line is counted once, whatever is printed.
	for _, args := range [][]string{{at("all")}, {"--verbose", at("all")}, {"--verbose", corpus}, {corpus}} {
		_, out, errs := runCLI(append([]string{"check"}, args...)...)
		total := 0
		_, counted, _ := strings.Cut(errs, " checked: ")
		for _, part := range strings.Split(strings.TrimSpace(counted), ", ") {
			n, word := 0, ""
			if _, err := fmt.Sscan(part, &n, &word); err != nil {
				t.Fatalf("%v: %q: %v", args, errs, err)
			}
			total += n
			if got := strings.Count(out, ": "+strings.TrimSuffix(word, "s")+": "); got != n {
				t.Errorf("%v: %s, printed %d\n%s", args, part, got, out)
			}
		}
		if total == 0 {
			t.Errorf("%v: %q", args, errs)
		}
	}
	if _, _, errs := runCLI("check", at("all")); errs != "3 files checked: 1 error, 3 warnings, 2 divergences, 1 question\n" {
		t.Errorf("%q", errs)
	}
}
