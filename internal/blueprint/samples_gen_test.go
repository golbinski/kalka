package blueprint

// The samples that carry signed review logs (samples/README.md) are
// rebuilt here after their text changes: the same authors, times, notes
// and decisions, with new plan hashes, ids and signatures. Run
//
//	KALKA_RESIGN_SAMPLES=1 go test ./internal/blueprint -run TestResignSamples

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResignSamples(t *testing.T) {
	if os.Getenv("KALKA_RESIGN_SAMPLES") == "" {
		t.Skip("set KALKA_RESIGN_SAMPLES=1 to rebuild the signed samples")
	}
	root := filepath.Join("..", "..", "samples", "blueprints")
	key := func(email string) Signer { return signerOf(testKey(strings.Split(email, "@")[0])) }
	at := func(e *Entry) time.Time {
		tm, err := time.Parse(TimeLayout, e.Timestamp)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	load := func(rel string) (*Document, []*Entry) {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		d, err := Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		var es []*Entry
		for _, it := range d.Items() {
			if it.Entry != nil {
				es = append(es, it.Entry)
			}
		}
		plan := string(raw)
		if i := strings.Index(plan, "\n## Review log"); i >= 0 {
			plan = plan[:i+1]
		}
		p, err := Parse([]byte(strings.TrimRight(plan, "\n") + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		return p, es
	}
	must := func(e *Entry, err error) *Entry {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	write := func(rel string, d *Document) {
		if err := os.WriteFile(filepath.Join(root, rel), d.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// releaseAndApproval re-signs a plan whose log is release v1 and its
	// approval.
	releaseAndApproval := func(p *Document, es []*Entry) {
		r, _ := es[0].Release()
		a, _ := es[1].Approved()
		p.AddEntry(must(NewRelease(p, es[0].Author, at(es[0]), 1, "", false, nil, r.Note, key(es[0].Author))))
		p.AddEntry(must(NewApproval(p, es[1].Author, at(es[1]), 1, p.PlanHash(), a.Note, key(es[1].Author))))
	}
	for _, rel := range []string{"library/return-creates-hold.md", "library/hold-blocks-lending.md"} {
		p, es := load(rel)
		releaseAndApproval(p, es)
		write(rel, p)
	}

	// The adoption: loans at v2 (v1 a snapshot), online-renewals proposing N1.
	dom, des := load("lending/loans-domain.md")
	bp, bes := load("lending/online-renewals.md")
	snap := filepath.Join("lending", ".kalka", "snapshots", dom.KalkaID(), "v1.md")
	v1, _ := load(snap)
	releaseAndApproval(bp, bes)
	write("lending/online-renewals.md", bp)

	r1, _ := des[0].Release()
	first := must(NewRelease(v1, des[0].Author, at(des[0]), 1, "", false, nil, r1.Note, key(des[0].Author)))
	v1.AddEntry(first)
	old, _ := des[1].Proposal()
	pr := Proposal{Target: old.Target, SourceTeam: old.SourceTeam, SourceID: bp.KalkaID(), SourceVersion: 1, SourcePlan: bp.PlanHash(), Items: bp.ProposalItems(old.Target, v1)}
	pe := must(NewProposal(v1, des[1].Author, at(des[1]), pr, key(des[1].Author)))
	v1.AddEntry(pe)
	dec, _ := des[2].Decision()
	dec.Re = pe.ID
	de := must(NewDecision(v1, des[2].Author, at(des[2]), dec, key(des[2].Author)))
	v1.AddEntry(de)
	log := string(v1.Bytes())
	log = log[strings.Index(log, "## Review log"):]
	d2, err := Parse([]byte(strings.TrimRight(string(dom.Bytes()), "\n") + "\n\n" + log))
	if err != nil {
		t.Fatal(err)
	}
	r2, _ := des[3].Release()
	d2.AddEntry(must(NewRelease(d2, des[3].Author, at(des[3]), 2, first.ID, false, []string{de.ID}, r2.Note, key(des[3].Author))))
	write("lending/loans-domain.md", d2)
}
