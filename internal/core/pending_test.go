package core

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

// standing is the item of the domain id as n sees it, in words.
func (n *node) standing(t *testing.T, id, item string) string {
	t.Helper()
	v, err := n.d.Document(t.Context(), n.d.rel(must(n.teamFile(id))))
	if err != nil {
		t.Fatal(err)
	}
	var p *check.Pending
	for _, r := range v.Invariants {
		if r.ID == item {
			p = r.Pending
		}
	}
	for k, s := range v.TermStanding {
		if strings.HasSuffix(k, "#"+item) {
			p = s.Pending
		}
	}
	for _, r := range v.Domain.Retired {
		if r.Name == item {
			p = &r.Pending
		}
	}
	if p == nil {
		return ""
	}
	return p.Text()
}

func domainWith(t *testing.T) (depot, courier *node, dpath, did string) {
	t.Helper()
	_, ns := teamOfN(t, "depot@parcels.example", "courier@parcels.example")
	depot, courier = ns[0], ns[1]
	file := filepath.Join(filepath.Base(depot.d.teamDirs()[0].Dir), "loans-domain.md")
	depot.write(file, loansDomainDoc)
	dpath = depot.path(file)
	waitStored(t, depot, dpath, "ten loans")
	depot.release(dpath, "")
	did = must2(depot.d.Store.Load(dpath)).Doc.KalkaID()
	depot.replicate(courier)
	return
}

// approvedPlan has n publish and approve a blueprint.
func approvedPlan(t *testing.T, n *node, file, text string) (path, id string, r ApproveResult) {
	t.Helper()
	n.write(file, text)
	_, title, _ := strings.Cut(text, "\n# ")
	title, _, _ = strings.Cut(title, "\n")
	waitStored(t, n, n.path(file), title)
	n.publish(file)
	path = n.path(file)
	r, err := n.d.Approve(path, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return path, must2(n.d.Store.Load(path)).Doc.KalkaID(), r
}

// From the adoption until the plan's owner says that it is built, on every
// machine; undone, and ended by a change of the plan's text, it is pending
// again.
//
// kalka: kalka.documents#pending-from-the-log
func TestPendingUntilImplemented(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	path, id, r := approvedPlan(t, courier, "renewals.md", renewalPlan)
	courier.replicate(depot)
	res, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: r.Proposed[0].Proposal, All: true})
	if err != nil {
		t.Fatal(err)
	}
	depot.release(dpath, "")
	depot.replicate(courier)
	want := func(pending bool) {
		t.Helper()
		for _, n := range []*node{depot, courier} {
			for item, text := range map[string]string{
				"N1":      "pending implementation, by “Online renewals”",
				"renewal": "pending implementation, by “Online renewals”",
				"L2":      "pending implementation, by “Online renewals”; until then: A loan is renewed at most twice",
				"L3":      "retirement pending implementation, by “Online renewals”; until then: A copy is on one loan at a time",
				"L1":      "",
			} {
				if !pending {
					text = ""
				}
				if got := n.standing(t, did, item); got != text {
					t.Errorf("%s, %s: %q, want %q", n.email, item, got, text)
				}
			}
		}
	}
	want(true)
	if res.Goals != nil {
		t.Errorf("goals %+v", res.Goals)
	}

	told, err := courier.d.Implement(path, true)
	if err != nil || len(told) != 1 || told[0].Proposal == "" || !told[0].Mark || told[0].Domain != "parcels/loans" {
		t.Fatalf("told %+v %v", told, err)
	}
	courier.replicate(depot)
	want(false)
	v, err := depot.d.Document(t.Context(), depot.d.rel(dpath))
	if err != nil || len(v.Domain.Implemented) != 1 || len(v.Domain.Since) != 1 || v.Domain.Since[0].Title != "Online renewals" {
		t.Fatalf("implemented plans %+v %v", v.Domain, err)
	}
	// Nothing is left to say, and saying it again writes nothing.
	path = must(courier.teamFile(id))
	if l := courier.d.unproposed(path, courier.teamDoc(id)); len(l) != 0 {
		t.Fatalf("left %+v", l)
	}

	if told, err = courier.d.Implement(path, false); err != nil || len(told) != 1 || told[0].Skipped != "" {
		t.Fatalf("undone %+v %v", told, err)
	}
	courier.replicate(depot)
	want(true)

	path = must(courier.teamFile(id))
	if _, err = courier.d.Implement(path, true); err != nil {
		t.Fatal(err)
	}
	path = must(courier.teamFile(id))
	editFile(t, courier, path, "Renew online.", "Renew online, at any hour.")
	rel, err := courier.d.Release(path, "", nil)
	if err != nil || !rel.MarkEnded || len(rel.Domains) != 1 {
		t.Fatalf("released %+v %v", rel, err)
	}
	courier.replicate(depot)
	want(true)

	// The domain's owner says it for the plan, and takes it back.
	if err := courier.d.ImplementedFor(must(courier.teamFile(did)), id, true); KindOf(err) != KindNotOwner {
		t.Fatalf("a member said it: %v", err)
	}
	if err := depot.d.ImplementedFor(dpath, id, true); err == nil || !strings.Contains(err.Error(), "that counts") {
		t.Fatalf("said over the plan's owner: %v", err)
	}
}

// Whoever adopts after the mark writes both, and a plan's owner who cannot
// reach the domain is told which one; its owner says it instead.
func TestImplementedInAnotherTeam(t *testing.T) {
	x := twoTeams(t)
	x.ewa.write("loans-domain.md", loansDomainDoc)
	dom := publishIn(t, x.ewa, "loans-domain.md", "parcel-ops", "ten loans")
	did := must2(x.ewa.d.Store.Load(dom)).Doc.KalkaID()
	plan := strings.Replace(renewalPlan, "parcels/loans@v1", "parcel-ops/loans@v1", 1)
	x.jan.write("renewals.md", plan)
	path := publishIn(t, x.jan, "renewals.md", "library-desk", "Online renewals")
	id := must2(x.jan.d.Store.Load(path)).Doc.KalkaID()
	if _, err := x.jan.d.Approve(path, "", nil); err != nil {
		t.Fatal(err)
	}
	roundIn(t, x.jan, x.ewa, x.lib)
	if _, err := x.ewa.d.AdoptFrom(AdoptRequest{Path: dom, All: true, Decline: map[string]string{"L2": ""}}, id); err != nil {
		t.Fatal(err)
	}
	if got := x.ewa.standing(t, did, "N1"); !strings.HasPrefix(got, "pending") {
		t.Fatalf("adopted: %q", got)
	}
	told, err := x.jan.d.Implement(path, true)
	if err != nil || len(told) != 1 || !strings.Contains(told[0].Skipped, "parcel-ops/loans") {
		t.Fatalf("told %+v %v", told, err)
	}
	// Ewa does it for the plan before the marked version has arrived.
	if err := x.ewa.d.ImplementedFor(dom, id, true); err != nil {
		t.Fatal(err)
	}
	if got := x.ewa.standing(t, did, "N1"); got != "" {
		t.Fatalf("said by the domain's owner: %q", got)
	}
	if err := x.ewa.d.ImplementedFor(dom, id, false); err != nil {
		t.Fatal(err)
	}
	if got := x.ewa.standing(t, did, "N1"); got == "" {
		t.Fatal("taken back, and still implemented")
	}
}

// Adopted after the mark, nothing is pending: the decision says it with.
func TestAdoptedAfterTheMark(t *testing.T) {
	x := twoTeams(t)
	x.ewa.write("loans-domain.md", loansDomainDoc)
	dom := publishIn(t, x.ewa, "loans-domain.md", "parcel-ops", "ten loans")
	did := must2(x.ewa.d.Store.Load(dom)).Doc.KalkaID()
	x.jan.write("renewals.md", strings.Replace(renewalPlan, "parcels/loans@v1", "parcel-ops/loans@v1", 1))
	path := publishIn(t, x.jan, "renewals.md", "library-desk", "Online renewals")
	id := must2(x.jan.d.Store.Load(path)).Doc.KalkaID()
	if _, err := x.jan.d.Approve(path, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := x.jan.d.Implement(path, true); err != nil {
		t.Fatal(err)
	}
	roundIn(t, x.jan, x.ewa, x.lib)
	if _, err := x.ewa.d.AdoptFrom(AdoptRequest{Path: dom, All: true}, id); err != nil {
		t.Fatal(err)
	}
	for _, item := range []string{"N1", "L2", "L3", "renewal"} {
		if got := x.ewa.standing(t, did, item); got != "" {
			t.Errorf("%s: %q", item, got)
		}
	}
	// A member of the domain's team who does not hold the plan sees the same.
	x.ewa.d.Release(dom, "", nil)
	roundIn(t, x.ewa, x.marek, x.ops)
	v, err := x.marek.d.Document(t.Context(), x.marek.d.rel(must(x.marek.teamFile(did))))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range v.Invariants {
		if r.ID == "N1" && (r.Pending != nil || len(r.From) != 1 || r.From[0].Implemented == "" || r.From[0].Title != "") {
			t.Errorf("marek sees %+v", r.Standing)
		}
	}
}

const handPlan = "---\nkalka_parent: parcels/loans@v1\n---\n# Desk limits\n\n## Plan\n\nLower the limits.\n\ngoal G1: Copies are back sooner\n"

// Items changed by hand belong to no plan until the domain's owner says so,
// before or after the release.
//
// kalka: kalka.documents#links-by-owner
func TestLinkByHand(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	path, id, _ := approvedPlan(t, courier, "limits.md", handPlan)
	courier.write("draft.md", strings.Replace(handPlan, "Desk limits", "Night limits", 1))
	waitStored(t, courier, courier.path("draft.md"), "Night limits")
	courier.publish("draft.md")
	draft := must2(courier.d.Store.Load(courier.path("draft.md"))).Doc.KalkaID()
	courier.replicate(depot)
	editFile(t, depot, dpath, "at most ten loans", "at most six loans")
	editFile(t, depot, dpath, "invariant L3: A copy is on one loan at a time", "invariant L4: The desk sees every loan")
	edits, err := depot.d.DomainEdits(dpath)
	if err != nil || len(edits.Plans) != 1 || edits.Plans[0].KalkaID != id || edits.Plans[0].Adopted {
		t.Fatalf("edits %+v %v", edits, err)
	}
	if got := fmt.Sprint(edits.Edits); got != "[{L1 invariant change } {L4 invariant new } {L3 invariant retire }]" {
		t.Fatalf("edits %s", got)
	}
	for _, item := range []string{"L1", "L4", "L3"} {
		if got := depot.standing(t, did, item); got != "" {
			t.Errorf("not linked, %s: %q", item, got)
		}
	}
	if _, err := depot.d.Link(dpath, "L1", draft); err == nil || !strings.Contains(err.Error(), "approve") {
		t.Fatalf("linked to a plan not approved: %v", err)
	}
	if _, err := courier.d.Link(must(courier.teamFile(did)), "L2", id); KindOf(err) != KindNotOwner {
		t.Fatalf("linked by a member: %v", err)
	}
	if _, err := depot.d.Link(dpath, "L2", "nothing"); err == nil {
		t.Fatal("linked to nothing")
	}
	link := func(item, plan string) LinkResult {
		t.Helper()
		r, err := depot.d.Link(dpath, item, plan)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	want := func(item, text string) {
		t.Helper()
		if got := depot.standing(t, did, item); got != text {
			t.Errorf("%s: %q, want %q", item, got, text)
		}
	}
	const by = "pending implementation, by “Desk limits”"
	link("L1", id)
	depot.release(dpath, "")
	link("L4", id) // after the release
	link("L3", id)
	want("L1", by+"; until then: A member has at most ten loans")
	want("L4", by)
	want("L3", "retirement "+by+"; until then: A copy is on one loan at a time")
	if _, err := depot.d.Link(dpath, "L4", id); err == nil {
		t.Error("linked twice")
	}
	link("L4", "")
	want("L4", "")
	if _, err := depot.d.Link(dpath, "L4", ""); err == nil {
		t.Error("unlinked twice")
	}
	// Renamed by hand it is another item, until it is linked.
	link("L4", id)
	editFile(t, depot, dpath, "invariant L4:", "invariant L5:")
	want("L5", "")
	link("L5", id)
	want("L5", by)

	// The plan's owner, known from the link, marks it; what is linked after
	// that is built already.
	depot.replicate(courier)
	if told, err := courier.d.Implement(path, true); err != nil || len(told) != 1 || told[0].Skipped != "" {
		t.Fatalf("told %+v %v", told, err)
	}
	courier.replicate(depot)
	want("L1", "")
	want("L5", "")
	editFile(t, depot, dpath, "renewed at most twice", "renewed once")
	link("L2", id)
	want("L2", "")
}

// Linked to a plan that is marked, and unknown to the domain before.
func TestLinkToAnImplementedPlan(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	path, id, _ := approvedPlan(t, courier, "limits.md", handPlan)
	if _, err := courier.d.Implement(path, true); err != nil {
		t.Fatal(err)
	}
	courier.replicate(depot)
	editFile(t, depot, dpath, "at most ten loans", "at most six loans")
	if _, err := depot.d.Link(dpath, "L1", id); err != nil {
		t.Fatal(err)
	}
	l := must2(depot.d.Store.Load(dpath)).Doc.FileItems()
	if b := l.From("L1", 0); len(b) != 1 || !b[0].Linked || b[0].Implemented == "" || b[0].Case != bp.CaseChange {
		t.Fatalf("from %+v", b)
	}
	if got := depot.standing(t, did, "L1"); got != "" {
		t.Errorf("pending: %q", got)
	}
}

// A rule that a plan brought names the plan's steps, by the name the domain's
// owner gave it: while the plan is open, and apart once it is implemented.
//
// kalka: kalka.language#guards-follow-the-item, kalka.language#built-is-said-apart
func TestGuardsOfAnAdoptedRule(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	path, id, r := approvedPlan(t, courier, "renewals.md", renewalPlan+
		"\n```trace\nlane code\nstep C1: Work out the due date\n  guards N1\n  change new\nstep C2: Count the renewals\n  guards L2\n  change new\n```\n")
	courier.replicate(depot)
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: r.Proposed[0].Proposal, Adopt: map[string]string{"N1": "same-due-date", "L2": "", "L3": "", "renewal": ""}}); err != nil {
		t.Fatal(err)
	}
	// want is who guards the rules, as <rule> <steps> / <steps when built>.
	want := func(when string, n *node, want string) {
		t.Helper()
		v, err := n.d.Document(t.Context(), n.d.rel(must(n.teamFile(did))))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range v.Invariants {
			s := r.ID
			for _, g := range r.GuardedBy {
				s += " " + g.Node
			}
			for _, g := range r.GuardedWhenBuiltBy {
				s += " /" + g.Node
			}
			got = append(got, s)
		}
		if g := strings.Join(got, ", "); g != want {
			t.Errorf("%s, %s: %s\nwant %s", when, n.email, g, want)
		}
	}
	want("adopted, not released", depot, "L1, L2 C2, same-due-date C1")
	depot.release(dpath, "")
	depot.replicate(courier)
	want("adopted", courier, "L1, L2 C2, same-due-date C1")
	if _, err := courier.d.Implement(path, true); err != nil {
		t.Fatal(err)
	}
	want("implemented", courier, "L1, L2 /C2, same-due-date /C1")
	if _, err := courier.d.Implement(must(courier.teamFile(id)), false); err != nil {
		t.Fatal(err)
	}
	want("the mark taken away", courier, "L1, L2 C2, same-due-date C1")
}
