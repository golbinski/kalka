package core

// Adoption (spec 6.21), with two daemons of one team: the depot owns the
// loans domain, the courier writes a blueprint for it.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules/ruletest"
	"github.com/golbinski/kalka/internal/syncproto"
)

const loansDomainDoc = "---\nkalka_kind: domain\nkalka_domain: loans\n---\n# Loans\n\n" +
	"```glossary\nterm loan: One copy lent to one member\n```\n\n" +
	"```invariants\ninvariant L1: A member has at most ten loans\ninvariant L2: A loan is renewed at most twice\ninvariant L3: A copy is on one loan at a time\n```\n"

const renewalPlan = "---\nkalka_parent: parcels/loans@v1\n---\n# Online renewals\n\n## Plan\n\nRenew online.\n\n" +
	"```invariants\nfor loans\n\ninvariant N1: Online and desk renewals give the same due date\ninvariant L2: A loan is renewed at most three times\nretires L3\n```\n\n" +
	"```glossary\nfor loans\nterm renewal: Another loan period for a copy already lent\n```\n"

// kalka: kalka.documents#decided-by-owner, kalka.documents#open-proposals-hold
func TestAdoption(t *testing.T) {
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	depot, courier := ns[0], ns[1]
	team := filepath.Base(depot.d.teamDirs()[0].Dir)
	depot.write(filepath.Join(team, "loans-domain.md"), loansDomainDoc)
	dpath := depot.path(filepath.Join(team, "loans-domain.md"))
	waitStored(t, depot, dpath, "ten loans")
	depot.release(dpath, "")
	did := must2(depot.d.Store.Load(dpath)).Doc.KalkaID()
	depot.replicate(courier)

	courier.write("renewals.md", renewalPlan)
	waitStored(t, courier, courier.path("renewals.md"), "Online renewals")
	courier.publish("renewals.md")
	path := courier.path("renewals.md")
	r, err := courier.d.Approve(path, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Proposed) != 1 || r.Proposed[0].Proposal == "" || r.Proposed[0].Items != 4 || r.Proposed[0].Domain != "parcels/loans" {
		t.Fatalf("proposed %+v", r.Proposed)
	}
	first := r.Proposed[0].Proposal
	// Again: nothing new.
	if lines, err := courier.d.ProposeFrom(path); err != nil || lines[0].Proposal != "" || !strings.Contains(lines[0].Skipped, "nothing new") {
		t.Fatalf("again: %+v %v", lines, err)
	}
	// Changed and approved again while open: a new batch supersedes it.
	editFile(t, courier, path, "same due date", "same due date and time")
	courier.publish("renewals.md")
	r, err = courier.d.Approve(path, "", nil)
	if err != nil || len(r.Proposed) != 1 || r.Proposed[0].Re != first {
		t.Fatalf("superseding %+v %v", r.Proposed, err)
	}
	second := r.Proposed[0].Proposal

	// The courier is not the domain's owner; comments cannot carry either kind.
	cdom, _ := courier.teamFile(did)
	if _, err := courier.d.Adopt(AdoptRequest{Path: cdom, Proposal: second, All: true}); KindOf(err) != KindNotOwner {
		t.Fatalf("a member decided: %v", err)
	}
	if _, err := courier.d.AddEntry(EntryRequest{Path: cdom, Kind: bp.KindProposal, Body: "x"}); err == nil {
		t.Fatal("a proposal by hand")
	}

	courier.replicate(depot)
	// The open proposal waits for the domain's owner, the superseded one no more.
	if w := waitingOf(t, depot); waitKinds(w) != WaitProposal || w[0].Proposal != second || w[0].By != courier.email {
		t.Fatalf("waiting for the depot: %+v", w)
	}
	if w := waitingOf(t, courier); len(w) != 0 {
		t.Fatalf("waiting for the courier: %+v", w)
	}
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: first, All: true}); KindOf(err) != KindAlreadyDecided {
		t.Fatalf("decided a superseded proposal: %v", err)
	}
	res, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: second, All: true, Decline: map[string]string{"L3": "the desk still uses it"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "partial" || res.Adopted["N1"] != "N1" || res.Adopted["L2"] != "L2" || res.Adopted["renewal"] != "renewal" {
		t.Fatalf("adopt %+v", res)
	}
	if w := waitingOf(t, depot); len(w) != 0 {
		t.Fatalf("decided, and still waiting: %+v", w)
	}
	raw := depot.read(filepath.Join(team, "loans-domain.md"))
	for _, want := range []string{"invariant N1: Online and desk renewals give the same due date and time", "invariant L2: A loan is renewed at most three times", "invariant L3: A copy", "term renewal: Another loan period"} {
		if !strings.Contains(raw, want) {
			t.Errorf("body lacks %q:\n%s", want, raw)
		}
	}
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: second, All: true}); KindOf(err) != KindAlreadyDecided {
		t.Fatalf("decided twice: %v", err)
	}
	// The release takes the decision up: the items are stamped.
	rel := depot.release(dpath, "renewals")
	f, _ := depot.d.Store.Load(dpath)
	var st *bp.ProposalState
	for _, s := range f.Doc.FileProposals() {
		if s.ID == second {
			st = &s
		}
	}
	if st == nil || st.Stamped != rel.Version || !st.Resolved() {
		t.Fatalf("not stamped: %+v", st)
	}

	// The blueprint sees what became of each item.
	depot.replicate(courier)
	v, err := courier.d.Document(context.Background(), courier.d.rel(path))
	if err != nil {
		t.Fatal(err)
	}
	// Its glossary block is drawn from its own terms, a domain pinned or not.
	if len(v.BlockTerms) != 1 || v.BlockTerms[0].Term != "renewal" || v.BlockTerms[0].For != "loans" || v.BlockTerms[0].Line == 0 {
		t.Errorf("block terms %+v", v.BlockTerms)
	}
	dv, err := depot.d.Document(context.Background(), depot.d.rel(dpath))
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, e := range dv.Entries {
		if e.Proposal != nil && e.Proposal.SourceTitle == "Online renewals" && len(e.Proposal.Items) == 4 {
			said["proposal"] = true
		}
		if e.Decision != nil && e.Decision.Re == second && len(e.Decision.Items) == 4 {
			said["decision"] = true
		}
	}
	if len(said) != 2 {
		t.Errorf("the log's proposal and decision are not read: %v", said)
	}
	lines := map[string]string{}
	for _, p := range v.Problems {
		if ruletest.In("for", p.Rule) {
			lines[p.Node] = p.Rule + " " + p.Message
		}
	}
	if !strings.HasPrefix(lines["N1"], "adopted-released N1: adopted as loans#N1 in v2") || !strings.HasPrefix(lines["L3"], "proposal-declined") ||
		!strings.Contains(lines["L3"], "the desk still uses it") || !strings.HasPrefix(lines["renewal"], "adopted-released") {
		t.Fatalf("lines %q", lines)
	}
	// Approved again with N1 changed: a change of N1, based on that version.
	editFile(t, courier, path, "same due date and time", "same due date, time and branch")
	courier.publish("renewals.md")
	r, err = courier.d.Approve(path, "", nil)
	if err != nil || len(r.Proposed) != 1 || r.Proposed[0].Items != 1 {
		t.Fatalf("re-approval %+v %v", r.Proposed, err)
	}
	courier.replicate(depot)
	f, _ = depot.d.Store.Load(dpath)
	ps := f.Doc.FileProposals()
	last := ps[len(ps)-1].Proposal.Items
	if len(last) != 1 || last[0].Name != "N1" || last[0].Case != bp.CaseChange || last[0].Base != rel.Version {
		t.Fatalf("change item %+v", last)
	}

	// A direct proposal by a member of the domain's team.
	pr, err := courier.d.Propose(must(courier.teamFile(did)), "```invariants\ninvariant D1: A fine never exceeds the copy's price\n```\n")
	if err != nil || pr.Items != 1 {
		t.Fatalf("direct %+v %v", pr, err)
	}
	// A name used twice refuses the text where an item is proposed, and not
	// where a trace beside the items has it: that is no part of the proposal.
	twice := "```invariants\ninvariant D2: A fine is paid once\n%s```\n\n```trace\nlane business\nstep B1: A fine is paid\n%s```\n"
	if _, err := courier.d.Propose(must(courier.teamFile(did)), fmt.Sprintf(twice, "invariant D2: A fine is waived once\n", "")); KindOf(err) != KindFormat || !strings.Contains(err.Error(), "D2") {
		t.Errorf("an item twice: %v", err)
	}
	if r, err := courier.d.Propose(must(courier.teamFile(did)), fmt.Sprintf(twice, "", "step B1: A fine is waived\n")); err != nil || r.Items != 1 {
		t.Errorf("a step twice: %+v %v", r, err)
	}
	if _, err := courier.d.Propose(must(courier.teamFile(did)), "Just a remark."); KindOf(err) != KindNothingProposed {
		t.Fatalf("a remark: %v", err)
	}
	// A domain with an open proposal does not move.
	courier.replicate(depot)
	if why := openProposals(must2(depot.d.Store.Load(dpath)).Doc); why == "" {
		t.Fatal("no open proposal")
	}
	if _, err := depot.d.CreateTeam("desk"); err != nil {
		t.Fatal(err)
	}
	if _, err := depot.d.Move(dpath, "desk", false); KindOf(err) != KindOpenProposals {
		t.Fatalf("moved with an open proposal: %v", err)
	}
}

func must2[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// What the owner can adopt from (spec 6.21): an approved blueprint whose
// items were not proposed, looked at without writing anything.
func TestAdoptSources(t *testing.T) {
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	depot, courier := ns[0], ns[1]
	team := filepath.Base(depot.d.teamDirs()[0].Dir)
	depot.write(filepath.Join(team, "loans-domain.md"), loansDomainDoc)
	dpath := depot.path(filepath.Join(team, "loans-domain.md"))
	waitStored(t, depot, dpath, "ten loans")
	depot.release(dpath, "")
	depot.replicate(courier)
	courier.write("renewals.md", renewalPlan)
	waitStored(t, courier, courier.path("renewals.md"), "Online renewals")
	courier.publish("renewals.md")
	path := courier.path("renewals.md")
	if _, err := courier.d.Approve(path, "", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := courier.d.AdoptSources(must(courier.teamFile(must2(depot.d.Store.Load(dpath)).Doc.KalkaID()))); err != nil || len(got) != 0 {
		t.Fatalf("proposed already, yet listed: %+v %v", got, err)
	}
	// Only the blueprint reaches the owner, not the proposal it made.
	f := must2(courier.d.Store.Load(path))
	id := f.Doc.KalkaID()
	h := depot.held(t, depot.d.teamDirs()[0].Team)
	if ok, ref := depot.d.applyReplica(h, courier.email, syncproto.TeamDoc{Team: h.dir.Team, KalkaID: id, Filename: "renewals.md", Content: string(f.Raw)}); !ok {
		t.Fatalf("not taken: %+v", ref)
	}
	before := depot.read(filepath.Join(team, "loans-domain.md"))
	got, err := depot.d.AdoptSources(dpath)
	if err != nil || len(got) != 1 || got[0].KalkaID != id || len(got[0].Items) != 4 {
		t.Fatalf("sources %+v %v", got, err)
	}
	if depot.read(filepath.Join(team, "loans-domain.md")) != before {
		t.Fatal("looking changed the domain")
	}
	res, err := depot.d.AdoptFrom(AdoptRequest{Path: dpath, Adopt: map[string]string{"N1": "L9"}, Decline: map[string]string{"L3": "still used"}}, id)
	if err != nil || res.Adopted["N1"] != "L9" || len(res.Adopted) != 1 {
		t.Fatalf("adopted %+v %v", res, err)
	}
	if got, err := depot.d.AdoptSources(dpath); err != nil || len(got) != 0 {
		t.Fatalf("decided already, yet listed: %+v %v", got, err)
	}
}
