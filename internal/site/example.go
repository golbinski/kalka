package site

import (
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

// Checked is what kalka says of an example: the lines kalka check prints,
// without notes, how much that is, the traces to draw, and the walkthroughs
// with what their stops show and find.
type Checked struct {
	Lines        string              `json:"lines"`
	Says         string              `json:"says"`
	Traces       []Trace             `json:"traces"`
	Walkthroughs []check.Walkthrough `json:"walkthroughs"`
}

// Trace is a trace as the app gets it from its API.
type Trace struct {
	bp.Trace
	Divergences []bp.Divergence `json:"divergences"`
	Graph       int             `json:"graph"`
}

// Check checks a document as kalka check does in a folder that also holds
// the documents beside.
func Check(name, text string, beside []string) Checked {
	out := Checked{Traces: []Trace{}, Walkthroughs: []check.Walkthrough{}}
	var b strings.Builder
	var said check.Printed
	doc, err := bp.Parse([]byte(text))
	if err != nil {
		out.Lines = name + ": " + err.Error() + "\n"
		out.Says = "not read"
		return out
	}
	res := check.Document(doc, check.Options{Domains: folderOf(beside)})
	out.Walkthroughs = append(out.Walkthroughs, res.Walkthroughs...)
	for _, p := range res.Problems {
		if p.Severity != bp.Note {
			said.Problem(&b, name, p)
		}
	}
	for i, t := range doc.Traces() {
		line := map[string]int{}
		for _, n := range t.Nodes {
			line[n.ID] = n.Line
		}
		v := Trace{Trace: t, Divergences: append([]bp.Divergence{}, res.Divergences[i]...), Graph: len(res.Divergences[i])}
		for _, d := range v.Divergences {
			if !d.Quiet() {
				said.Divergence(&b, name, line[d.Node], d)
			}
		}
		out.Traces = append(out.Traces, v)
	}
	out.Lines, out.Says = b.String(), said.Counts()
	if out.Says == "" {
		out.Says = "no problems"
	}
	return out
}

// domains are the domain documents beside an example, as a repository has
// them: with no team and no versions (spec 14.1).
type domains map[string]*bp.Document

func folderOf(texts []string) domains {
	out := domains{}
	for _, t := range texts {
		if d, err := bp.Parse([]byte(t)); err == nil && d.IsDomain() && d.Team() == "" {
			out[d.DomainName()] = d
		}
	}
	return out
}

// Version implements check.Domains.
func (d domains) Version(team, domain string, v int64) *bp.Document {
	if team != "" || v != 0 {
		return nil
	}
	return d[domain]
}

// Latest implements check.Domains: no document here has a version.
func (domains) Latest(string, string) int64 { return 0 }
