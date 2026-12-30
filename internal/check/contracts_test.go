package check_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

const contractEpic = "7c1d0a4e-2f3b-4c8a-9d21-5b6e7f8a9c01"

// held is the domain versions and plan nodes of a test.
type held struct {
	domains map[string]*bp.Document // team/domain@vN
	plan    map[string]*bp.Document // kalka_id
}

func (h held) Version(team, domain string, v int64) *bp.Document {
	return h.domains[fmt.Sprintf("%s/%s@v%d", team, domain, v)]
}

func (h held) Latest(team, domain string) int64 {
	var v int64
	for _, d := range h.domains {
		if d.Team() == team && d.DomainName() == domain {
			v = max(v, d.DomainVersion())
		}
	}
	return v
}

func (h held) ByID(id string) *bp.Document { return h.plan[id] }

func (h held) Children(string) []*bp.Document { return nil }

func (h held) options() check.Options { return check.Options{Domains: h, Docs: h} }

func parsed(t *testing.T, fm, body string) *bp.Document {
	t.Helper()
	d, err := bp.Parse([]byte("---\n" + fm + "---\n# Loans\n\n## Plan\n\n" + body))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func fenced(word, body string) string { return "```" + word + "\n" + body + "```\n\n" }

func steps(body string) string { return fenced("trace", "lane code\n"+body) }

// contractHeld is the loans domain, its renewals subdomain, a catalogue
// that also says copy, and an epic over them.
func contractHeld(t *testing.T) held {
	t.Helper()
	domain := func(name, extra, body string) *bp.Document {
		return parsed(t, "kalka_kind: domain\nkalka_domain: "+name+"\nkalka_team: lending\nkalka_version: 1\n"+extra, body)
	}
	h := held{domains: map[string]*bp.Document{}, plan: map[string]*bp.Document{}}
	h.domains["lending/loans@v1"] = domain("loans", "", fenced("glossary",
		"term loan: One copy lent to one member\n  form loans\n  alias borrowing\n"+
			"term copy: One physical item of a title\n  form copies\n")+
		fenced("invariants", "invariant L1: A copy is on at most one loan\ninvariant L2: A borrowing is listed for the desk\ninvariant L3: A loan ends once\ninvariant L4: Every loan has a due date\n"))
	h.domains["lending/loans.renewals@v1"] = domain("loans.renewals", "kalka_parent: lending/loans@v1\n",
		fenced("glossary", "term renewal: A later due date for a loan\n  form renewals\n")+
			fenced("invariants", "invariant R1: A loan has at most two renewals\n"))
	h.domains["lending/catalogue@v1"] = domain("catalogue", "", fenced("glossary", "term copy: One scan of a record\n")+
		fenced("invariants", "invariant K1: Every copy has one record\n"))
	h.plan[contractEpic] = parsed(t, "kalka_id: "+contractEpic+"\nkalka_parent: lending/loans.renewals@v1\n",
		fenced("invariants", "invariant E1: A renewal is written down\ninvariant E2: A loan is never lost\n"))
	return h
}

// unguarded lists the unguarded-change records as "step detail".
func unguarded(doc *bp.Document, o check.Options) []string {
	var out []string
	for _, ds := range check.Divergences(doc, o) {
		for _, d := range ds {
			if d.Class == bp.DivUnguardedChange {
				out = append(out, d.Node+" "+d.Detail)
			}
		}
	}
	return out
}

func t026(r check.Result) []string {
	var out []string
	for _, p := range r.Problems {
		if p.Rule == "changes-unknown-term" {
			out = append(out, p.Message)
		}
	}
	return out
}

func equal(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestUnguardedChange(t *testing.T) {
	h := contractHeld(t)
	child := "kalka_parent: " + contractEpic + "\n"

	// Own first, then the plan above, then the domain nodes root first. L2
	// mentions the term only by its alias, while changes resolves one.
	doc := parsed(t, child, fenced("invariants", "invariant O1: A loan is shown to the desk\n")+
		steps("step C1: Record\n  changes borrowing\n"))
	equal(t, unguarded(doc, h.options()), "C1 O1 (loan)", "C1 parent#E2 (loan)", "C1 loans#L1 (loan)", "C1 loans#L3 (loan)",
		"C1 loans#L4 (loan)", "C1 loans.renewals#R1 (loan)")

	// Every way of naming an invariant guards it; a form resolves.
	doc = parsed(t, child, fenced("invariants", "invariant O1: A loan is shown to the desk\n")+
		steps("step C1: Record\n  changes loans\n  guards O1\n  guards parent#E2\n  guards loans#L1\n  guards lending/loans#L3\n  guards loans#L4\n  guards loans.renewals#R1\n"))
	equal(t, unguarded(doc, h.options()))

	// A removed step changes nothing.
	doc = parsed(t, child, steps("step C1: Record\n  changes loan\n  change removed\n"))
	equal(t, unguarded(doc, h.options()))

	// The terms of one invariant are one record, and a domain document may
	// name itself.
	own := h.domains["lending/catalogue@v1"]
	doc = parsed(t, "kalka_kind: domain\nkalka_domain: catalogue\nkalka_team: lending\nkalka_version: 1\n",
		fenced("glossary", "term copy: One scan of a record\nterm record: What the catalogue says of a title\n")+
			fenced("invariants", "invariant K1: Every copy has one record\n")+
			steps("step C1: Scan\n  changes record\n  changes copy\n  next C2\nstep C2: File\n  changes copy\n  guards catalogue#K1\n"))
	equal(t, unguarded(doc, check.Options{Domains: held{domains: map[string]*bp.Document{"lending/catalogue@v1": own}}}), "C1 K1 (record, copy)")
}

func TestUnguardedChangeForBlock(t *testing.T) {
	h := contractHeld(t)
	child := "kalka_parent: " + contractEpic + "\n"
	changed := fenced("invariants", "for loans\ninvariant L3: A loan ends once, at the desk\ninvariant N1: A copy is scanned\n")

	// The plan's text of L3 is reported in L3's place, and once; N1 is the
	// plan's own.
	doc := parsed(t, child, changed+steps("step C1: Scan\n  changes loan\n  changes copy\n"))
	equal(t, unguarded(doc, h.options()), "C1 L3 (loan)", "C1 N1 (copy)", "C1 parent#E2 (loan)", "C1 loans#L1 (loan, copy)",
		"C1 loans#L4 (loan)", "C1 loans.renewals#R1 (loan)")

	// Guarded by either name.
	for _, ref := range []string{"L3", "loans#L3"} {
		doc = parsed(t, child, changed+steps("step C1: Scan\n  changes loan\n  guards "+ref+"\n"))
		if got := unguarded(doc, h.options()); slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "L3") }) {
			t.Errorf("guards %s: %v", ref, got)
		}
	}

	// A retired invariant binds nothing.
	doc = parsed(t, child, fenced("invariants", "for loans\nretires L1\nretires L4\n")+steps("step C1: Scan\n  changes loan\n"))
	equal(t, unguarded(doc, h.options()), "C1 parent#E2 (loan)", "C1 loans#L3 (loan)", "C1 loans.renewals#R1 (loan)")
}

func TestUnguardedChangeTwoPaths(t *testing.T) {
	h := contractHeld(t)
	both := "kalka_parent: [lending/loans@v1, lending/catalogue@v1]\n"

	// A word two domains define: every meaning, each in its own domain's
	// statements, or the one a qualifier picks.
	doc := parsed(t, both, steps("step C1: Scan\n  changes copy\n"))
	equal(t, unguarded(doc, h.options()), "C1 loans#L1 (copy)", "C1 catalogue#K1 (copy)")
	for _, v := range []string{"catalogue#copy", "lending/catalogue#copy"} {
		doc = parsed(t, both, steps("step C1: Scan\n  changes "+v+"\n"))
		equal(t, unguarded(doc, h.options()), "C1 catalogue#K1 (copy)")
	}
	equal(t, t026(check.Document(doc, h.options())))
}

func TestContractsPartialKnowledge(t *testing.T) {
	h := contractHeld(t)
	body := steps("step C1: Scan\n  changes loan\n  changes nothing\n")
	for name, c := range map[string]struct {
		fm string
		o  check.Options
	}{
		"no domains":      {"kalka_parent: lending/loans@v1\n", check.Options{}},
		"missing version": {"kalka_parent: lending/loans@v2\n", h.options()},
		"one of two":      {"kalka_parent: [lending/loans@v1, lending/members@v1]\n", h.options()},
		"missing parent":  {"kalka_parent: 00000000-0000-4000-8000-000000000000\n", h.options()},
	} {
		doc := parsed(t, c.fm, body)
		if got := unguarded(doc, c.o); len(got) > 0 {
			t.Errorf("%s: %v", name, got)
		}
		if got := t026(check.Document(doc, c.o)); len(got) > 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestChangesNamesNoTerm(t *testing.T) {
	h := contractHeld(t)
	doc := parsed(t, "kalka_parent: lending/loans@v1\n",
		steps("step C1: Scan\n  changes shelf\n  changes new\n  changes catalogue#copy\n  next C2\nstep C2: File\n  changes Copies\n  guards loans#L1\n"))
	equal(t, t026(check.Document(doc, h.options())),
		"trace 1, step C1: changes shelf names no term of the glossary; write a term it has (or a form or alias of one), or define shelf in a glossary block",
		"trace 1, step C1: changes new names no term; did you mean change new?",
		"trace 1, step C1: changes catalogue#copy names no term of the glossary; write a term it has (or a form or alias of one), or define copy in a glossary block")
	equal(t, t026(check.Document(parsed(t, "", steps("step C1: Scan\n  changes loan\n")), check.Options{})),
		"trace 1, step C1: changes loan: the document has no glossary; name the domain in kalka_parent, or define loan in a glossary block")
}

const orderTrace = "lane business\n" +
	"step B1: Return\n  ensures returned: the loan is closed\n  next B2\n  next B3\n" +
	"step B2: Lend\n  realizes G1\n" +
	"step B3: Stop\n" +
	"lane code\n" +
	"step C1: Choose\n  next C2: known\n  next C3: unknown\n" +
	"step C2: Close\n  realizes B1\n  changes loan\n  next C4\n" +
	"step C3: Set aside\n  next C4\n" +
	"step C4: Shelve\n  requires closed\n" +
	"step C5: Mark\n  ensures closed\n"

func TestContractDivergenceOrder(t *testing.T) {
	h := contractHeld(t)
	body := fenced("goals", "goal G1: The copy is back\n") + fenced("trace", orderTrace)
	doc := parsed(t, "kalka_parent: lending/loans@v1\n", body)
	var got []string
	for _, d := range check.Divergences(doc, h.options())[0] {
		if d.Class == bp.DivUnestablished || d.Class == bp.DivDropped || d.Class == bp.DivUnguardedChange || d.Class == bp.DivPartlyReached {
			got = append(got, d.Node+" "+d.Class)
		}
	}
	got = slices.Compact(got)
	equal(t, got, "B1 dropped", "B3 partly-reached", "C2 unguarded-change", "C4 unestablished")

	// Without the knowledge path the block's own list stands.
	own := doc.Traces()[0].Divergences
	if a, b := fmt.Sprint(check.Divergences(doc, check.Options{})[0]), fmt.Sprint(own); a != b {
		t.Errorf("got %s, want %s", a, b)
	}
}

func TestContractsDeterministic(t *testing.T) {
	h := contractHeld(t)
	doc := parsed(t, "kalka_parent: [lending/loans@v1, lending/catalogue@v1]\n",
		fenced("invariants", "for loans\ninvariant L3: A loan of a copy ends once\n")+
			steps("step C1: Scan\n  changes copy\n  changes loan\n  changes shelf\n"))
	run := func() string {
		r := check.Document(doc, h.options())
		b, err := json.Marshal([]any{r.Divergences, r.Problems, check.Context("a.md", doc, h.options(), false).Contracts})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	want := run()
	for range 50 {
		if got := run(); got != want {
			t.Fatalf("got %s\nwant %s", got, want)
		}
	}
}

func TestContextContracts(t *testing.T) {
	h := contractHeld(t)
	doc := parsed(t, "kalka_parent: lending/loans@v1\n", fenced("trace", "lane business\n"+
		"step B1: Return\n  ensures returned: the loan is closed\n  next B2\n"+
		"step B2: Tell\n  requires returned\n  requires queued: the title has a hold\n"+
		"lane code\nstep C1: Record\n  realizes B1\n  ensures returned\n  changes loan\n  guards loans#L1\n  guards loans#L4\n  requires gone\n  change removed\n"+
		"step C2: Close\n  realizes B1\n  ensures returned\n  changes loan\n  guards loans#L1\n  guards loans#L4\n"))
	c := check.Context("a.md", doc, h.options(), false)
	md := c.Markdown()
	want := "## Contracts of the trace\n\n" +
		"- returned: the loan is closed (ensured by B1, C2; required by B2)\n" +
		"- queued: the title has a hold (required by B2)\n" +
		"- Lane business assumes: queued\n" +
		"- Step B2: assumed queued: no step of lane business makes it true\n" +
		"- Step C2: unguarded-change loan: add guards loans#L3?\n  - loans#L3: A loan ends once\n\n" +
		"## Invariants\n"
	if !strings.Contains(md, want) {
		t.Errorf("markdown:\n%s", md)
	}
	if !slices.Contains(c.Focus.Open, "step C2: unguarded-change loan: add guards loans#L3?") {
		t.Errorf("open items %q", c.Focus.Open)
	}

	// Several traces: each is named.
	doc = parsed(t, "", steps("step A1: Look\n")+fenced("trace", "lane code\nstep C1: Close\n  ensures shut: the desk is shut\n"))
	if md := check.Context("a.md", doc, check.Options{}, false).Markdown(); !strings.Contains(md, "## Contracts of the trace\n\n### Trace 2: Plan\n\n- shut: the desk is shut (ensured by C1)\n") &&
		!strings.Contains(md, "## Contracts of the trace\n\n### Trace 2\n\n- shut: the desk is shut (ensured by C1)\n") {
		t.Errorf("markdown:\n%s", md)
	}

	// A document without contracts says nothing of them.
	c = check.Context("a.md", parsed(t, "kalka_parent: lending/loans@v1\n", steps("step C1: Look\n")), h.options(), false)
	b, _ := json.Marshal(c)
	if strings.Contains(string(b), `"contracts"`) || strings.Contains(c.Markdown(), "Contracts") {
		t.Errorf("context:\n%s", b)
	}
}

// The context says which step ends a condition.
func TestContextConditionEnded(t *testing.T) {
	doc := parsed(t, "kalka_kind: blueprint\n", steps("step C1: a\n  ensures held: the copy waits\n  next C2\nstep C2: b\n  requires held\n  ends held\n"))
	if md := check.Context("a.md", doc, check.Options{}, false).Markdown(); !strings.Contains(md, "- held: the copy waits (ensured by C1; required by C2; ended by C2)\n") {
		t.Fatalf("context\n%s", md)
	}
}
