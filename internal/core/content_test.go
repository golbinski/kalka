package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/rules/ruletest"
)

// brokenPlan has errors in its typed blocks, none of them blocking.
const brokenPlan = `# Parcel lockers

## Plan

Install lockers by the loading bay.

` + "```goals\ngoal G1: Lockers open\ngoal G1: Lockers close\n  realizes G9\n```\n\n" +
	"```invariants\nInvariant N1: A locker holds one parcel\n```\n\n" +
	"```glossary\nterm locker: A box\nterm locker: A bank of boxes\n```\n\n" +
	"```trace\nlane business\nstep B1: Open\n  next B7\n  guards N8\n```\n"

// Whatever a document says, its owner and its readers can act on it; only a
// file that cannot be signed or merged safely is refused.
//
// kalka: kalka#content-never-blocks
func TestContentNeverBlocks(t *testing.T) {
	x := twoTeams(t)
	x.ewa.write("lockers.md", brokenPlan)
	waitStored(t, x.ewa, x.ewa.path("lockers.md"), "loading bay")
	r, err := x.ewa.d.Publish(x.ewa.path("lockers.md"), "parcel-ops", "")
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	path := r.Path
	v, err := x.ewa.d.Document(t.Context(), x.ewa.d.rel(path))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, p := range v.Problems {
		for _, part := range []string{"block", "trace", "glossary"} {
			if ruletest.In(part, p.Rule) {
				found[string(p.Severity)+" "+part] = true
			}
		}
		if p.Severity == bp.Blocking {
			t.Fatalf("%s blocks: %s", p.Rule, p.Message)
		}
	}
	for _, want := range []string{"error block", "error trace", "error glossary"} {
		if !found[want] {
			t.Errorf("the plan has no %s: %v", want, found)
		}
	}

	// What signs or sends the document. Each is tried on the plan with
	// errors, then on the file that is broken.
	type act struct {
		name string
		do   func() error
	}
	signs := []act{
		{"release", func() error {
			raw, _ := os.ReadFile(path)
			editFile(t, x.ewa, path, "loading bay", "loading bay and the gate")
			_, err := x.ewa.d.Release(path, "", nil)
			if err != nil {
				os.WriteFile(path, raw, 0o644)
				waitStored(t, x.ewa, path, "loading bay")
			}
			return err
		}},
		{"split off a seed", func() error {
			_, err := x.ewa.d.Bud(BudRequest{Path: path, Title: "Lockers at night", Problem: "Nobody is there at night."})
			return err
		}},
		{"copy", func() error { _, err := x.ewa.d.Copy(path, "library-desk"); return err }},
		{"change the owner", func() error { _, err := x.ewa.d.Reassign(path, x.marek.email); return err }},
	}
	if _, err := x.ewa.d.AddEntry(EntryRequest{Path: path, Kind: bp.KindComment, Anchor: "plan", Body: "Which gate?"}); err != nil {
		t.Errorf("comment: %v", err)
	}
	if _, err := x.ewa.d.Approve(path, "", nil); err != nil {
		t.Errorf("approve: %v", err)
	}
	for _, s := range signs {
		if err := s.do(); err != nil {
			t.Errorf("%s: %v", s.name, err)
		}
	}

	// A code fence never closed: where the text ends, nobody can tell.
	x.ewa.write("night.md", strings.Replace(brokenPlan, "Parcel lockers", "Night lockers", 1))
	waitStored(t, x.ewa, x.ewa.path("night.md"), "Night lockers")
	if r, err = x.ewa.d.Publish(x.ewa.path("night.md"), "parcel-ops", ""); err != nil {
		t.Fatal(err)
	}
	path = r.Path
	editFile(t, x.ewa, path, "Install lockers", "~~~\n\nInstall lockers")
	signs = append(signs,
		act{"move", func() error { _, err := x.ewa.d.Move(path, "library-desk", false); return err }},
		act{"hand off", func() error { _, err := x.ewa.d.Handoff(path, x.marek.email); return err }})
	for _, s := range signs {
		if err := s.do(); err == nil {
			t.Errorf("%s: a file with a blocking diagnostic was taken", s.name)
		} else if !strings.Contains(err.Error(), "night.md has format errors; run `kalka check ") {
			t.Errorf("%s: refused with %q", s.name, err)
		}
	}
}

// A Personal file that has an id and names no owner is the local user's:
// publishing it writes the owner (spec 6.2, 7.1). In a team's folder the
// refusal says what is missing.
func TestPublishWithoutOwner(t *testing.T) {
	x := twoTeams(t)
	x.ewa.write("night.md", "---\nkalka_id: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11\n---\n\n# Night pickup\n")
	waitStored(t, x.ewa, x.ewa.path("night.md"), "Night pickup")
	r, err := x.ewa.d.Publish(x.ewa.path("night.md"), "parcel-ops", "")
	if err != nil || r.Version != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	v, err := x.ewa.d.Document(t.Context(), r.Path)
	if err != nil || v.Owner != x.ewa.email {
		t.Fatalf("owner %q %v", v.Owner, err)
	}
	path := filepath.Join(filepath.Dir(r.Path), "day.md")
	if err := os.WriteFile(path, []byte("---\nkalka_id: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c12\n---\n\n# Day pickup\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitStored(t, x.ewa, path, "Day pickup")
	if _, err := x.ewa.d.Publish(path, "", ""); err == nil || !strings.Contains(err.Error(), "names no owner") {
		t.Errorf("in the team's folder: %v", err)
	}
}
