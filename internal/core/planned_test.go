package core

import (
	"strings"
	"testing"

	"github.com/golbinski/kalka/internal/check"
	"github.com/golbinski/kalka/internal/rules"
)

// Two members propose different texts for one rule. Both plans are warned, the
// owner sees the other text before they choose, and nothing is compared any
// more once the owner declined one, or adopted it and released the domain.
//
// kalka: kalka.language#one-text-can-hold, kalka.language#would-be-changed-is-said
func TestTwoProposalsForOneRule(t *testing.T) {
	depot, courier, dpath, did := domainWith(t)
	plan := func(title, text string) string {
		return "---\nkalka_parent: parcels/loans@v1\n---\n# " + title + "\n\n```invariants\nfor loans\ninvariant L2: " + text + "\n```\n"
	}
	cpath, _, r := approvedPlan(t, courier, "often.md", plan("Renew often", "A loan is renewed at most five times"))
	first := r.Proposed[0].Proposal
	courier.replicate(depot)
	_, _, r = approvedPlan(t, depot, "never.md", plan("Never renew", "A loan is not renewed"))
	second := r.Proposed[0].Proposal
	depot.replicate(courier)

	warned := func(n *node, path string) string {
		t.Helper()
		v, err := n.d.Document(t.Context(), n.d.rel(path))
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range v.Problems {
			if p.Rule == rules.ChangedByTwoPlans {
				out = append(out, p.Message)
			}
		}
		return strings.Join(out, "\n")
	}
	said := func(b check.WouldBe) string {
		var out []string
		for _, p := range b.Changed {
			out = append(out, p.Title+": "+p.Text)
		}
		return strings.Join(out, "; ")
	}
	domain := func(n *node) (row string, others map[string]string) {
		t.Helper()
		v, err := n.d.Document(t.Context(), n.d.rel(must(n.teamFile(did))))
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range v.Invariants {
			if r.ID == "L2" {
				row = said(r.WouldBe)
			}
		}
		others = map[string]string{}
		for _, p := range v.Domain.Proposals {
			others[p.ID] = said(p.Others["L2"])
		}
		return row, others
	}
	dplan := depot.path("never.md")
	if p, err := depot.teamFile(must2(depot.d.Store.Load(dplan)).Doc.KalkaID()); err == nil {
		dplan = p
	}

	if got := warned(courier, cpath); !strings.Contains(got, `"Never renew" also changes loans#L2, to: A loan is not renewed`) {
		t.Errorf("the courier's plan: %q", got)
	}
	if got := warned(depot, dplan); !strings.Contains(got, `"Renew often" also changes loans#L2, to: A loan is renewed at most five times`) {
		t.Errorf("the depot's plan: %q", got)
	}
	row, others := domain(depot)
	if !strings.Contains(row, "Never renew: A loan is not renewed") || !strings.Contains(row, "Renew often: A loan is renewed at most five times") {
		t.Errorf("the rule: %q", row)
	}
	if others[first] != "Never renew: A loan is not renewed" || others[second] != "Renew often: A loan is renewed at most five times" {
		t.Errorf("the dialogs: %v", others)
	}

	// Adopted, and not released: the other plan is warned still, and the domain
	// does not list what its text says already.
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: first, All: true}); err != nil {
		t.Fatal(err)
	}
	if got := warned(depot, dplan); !strings.Contains(got, "Renew often") {
		t.Errorf("adopted, not released: %q", got)
	}
	if row, _ := domain(depot); row != "Never renew: A loan is not renewed" {
		t.Errorf("the rule, adopted: %q", row)
	}
	depot.release(dpath, "")
	if got := warned(depot, dplan); got != "" {
		t.Errorf("released: %q", got)
	}
	depot.replicate(courier)
	if got := warned(courier, cpath); got != "" {
		t.Errorf("released, the adopted plan: %q", got)
	}
	// Declined, the second wants nothing any more either.
	if _, err := depot.d.Adopt(AdoptRequest{Path: dpath, Proposal: second, Decline: map[string]string{"L2": "no"}}); err != nil {
		t.Fatal(err)
	}
	if row, _ := domain(depot); row != "" {
		t.Errorf("the rule, declined: %q", row)
	}
}
