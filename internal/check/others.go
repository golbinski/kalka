package check

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// A plan that forgets a domain learns from nothing that the domain exists.
// kalka cannot tell whether the plan could break its rules, so it names the
// domains there are, and the author decides (spec 6.18).

// otherDomainsShown is how many of them a context prints.
const otherDomainsShown = 20

// HeldDomain is a domain that a plan here could name.
type HeldDomain struct{ Team, Name, Title string }

// EveryDomain lists the domains held, each once; a Domains may implement it.
type EveryDomain interface{ EveryDomain() []HeldDomain }

// OtherDomain is a domain that a plan does not name, as kalka_parent would
// name it, without its version.
type OtherDomain struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	// Team is the one it belongs to, as a link to it needs it.
	Team   string `json:"-"`
	Domain string `json:"-"`
}

// OtherDomains are the domains held that doc does not rest on: those of a
// tree it does first, each by name. None for a domain document, and none
// while a plan node above is not here, since it says which are named.
func OtherDomains(doc *bp.Document, c DomainContext, ds Domains) []OtherDomain {
	every, ok := ds.(EveryDomain)
	if !ok || doc.IsDomain() || c.top == nil {
		return nil
	}
	root := func(name string) string { s, _, _ := strings.Cut(name, "."); return s }
	named, roots := map[string]bool{}, map[string]bool{}
	for _, p := range c.Paths {
		for _, r := range append([]bp.DomainRef{p.Ref}, p.Refs...) {
			named[key(r.Team, r.Domain)], roots[root(r.Domain)] = true, true
		}
		if p.Missing != nil {
			named[key(p.Missing.Team, p.Missing.Domain)] = true
		}
	}
	var out []OtherDomain
	for _, h := range every.EveryDomain() {
		// A document without a team serves a pin of any.
		if named[key(h.Team, h.Name)] || h.Team == "" && slices.ContainsFunc(c.Paths, func(p DomainPath) bool {
			return slices.ContainsFunc(append([]bp.DomainRef{p.Ref}, p.Refs...), func(r bp.DomainRef) bool { return r.Domain == h.Name })
		}) {
			continue
		}
		out = append(out, OtherDomain{Name: bp.NodeName(h.Team, h.Name), Title: h.Title, Team: h.Team, Domain: h.Name})
	}
	far := func(o OtherDomain) int {
		if roots[root(o.Domain)] {
			return 0
		}
		return 1
	}
	slices.SortFunc(out, func(a, b OtherDomain) int {
		return cmp.Or(cmp.Compare(far(a), far(b)), cmp.Compare(a.Domain, b.Domain), cmp.Compare(a.Team, b.Team))
	})
	return out
}

// others fills the list, and where a domain would be named.
func (x *ctx) others() {
	x.c.OtherDomains = OtherDomains(x.doc, x.lens.Domains, x.o.Domains)
	if t := x.lens.Domains.top; t != nil && t != x.doc {
		x.c.namedIn = t.Title()
	}
}

func (c AgentContext) writeOthers(b *strings.Builder) {
	if len(c.OtherDomains) == 0 {
		return
	}
	b.WriteString("- Other domains here, which this plan does not name; nothing of them is listed below:\n")
	for _, o := range c.OtherDomains[:min(len(c.OtherDomains), otherDomainsShown)] {
		fmt.Fprintf(b, "  - %s: %s\n", o.Name, o.Title)
	}
	if n := len(c.OtherDomains) - otherDomainsShown; n > 0 {
		fmt.Fprintf(b, "  - and %d more\n", n)
	}
	if c.namedIn != "" {
		fmt.Fprintf(b, "  The domains are named in the plan above, %q: name one there if this plan could break its rules.", c.namedIn)
	} else {
		b.WriteString("  Name one in kalka_parent if the plan could break its rules.")
	}
	b.WriteString(" `kalka invariants <file>` lists them.\n")
}
