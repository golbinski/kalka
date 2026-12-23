package blueprint

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/golbinski/kalka/internal/name"
)

// Frontmatter keys of domain documents (spec 6.2, 6.12).
const (
	KeyKind    = name.Product + "_kind"
	KeyDomain  = name.Product + "_domain"
	KeyVersion = name.Product + "_version"

	KindBlueprint = "blueprint"
	KindSeed      = "seed"
	KindDomain    = "domain"
)

// Kind is kalka_kind: blueprint, seed or domain. A document without the
// key, or with a value kalka doesn't know, is a blueprint (spec 6.2).
func (d *Document) Kind() string {
	switch v := d.get(KeyKind); v {
	case KindSeed, KindDomain:
		return v
	}
	return KindBlueprint
}

var (
	// A domain name is a path in the domain tree: segments joined by dots
	// (spec 6.12).
	domainNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(?:\.[a-z0-9][a-z0-9-]*)*$`)
	domainRefRe  = regexp.MustCompile(`^([a-z0-9][a-z0-9-]*)/([a-z0-9][a-z0-9-]*(?:\.[a-z0-9][a-z0-9-]*)*)@v([1-9][0-9]{0,17})$`)
)

// IsDomain reports `kalka_kind: domain`.
func (d *Document) IsDomain() bool { return d.get(KeyKind) == KindDomain }

// DomainName is a domain document's `kalka_domain:`, or "" when the document is
// not a domain document or the name is not valid.
func (d *Document) DomainName() string {
	if !d.IsDomain() {
		return ""
	}
	if v := d.get(KeyDomain); domainNameRe.MatchString(v) && v != ParentRef {
		return v
	}
	return ""
}

// ValidDomainName reports a domain name: dotted segments, not "parent".
func ValidDomainName(s string) bool { return domainNameRe.MatchString(s) && s != ParentRef }

// DomainParent is the parent version a domain node pins with
// kalka_parent: <team>/<domain>@v<N> (spec 6.12), or names as <domain>.
func (d *Document) DomainParent() (DomainRef, bool) {
	if !d.IsDomain() {
		return DomainRef{}, false
	}
	return d.domainPin(d.get(KeyParent))
}

// DomainVersion is a domain document's `kalka_version:`, or 0.
func (d *Document) DomainVersion() int64 {
	v, err := strconv.ParseInt(d.get(KeyVersion), 10, 64)
	if err != nil || v < 1 {
		return 0
	}
	return v
}

// DomainRef is a reference to one version of a team's domain (spec 6.12),
// or, with no team and no version, to the domain as the folder holds it:
// a document that names no team and has no version (spec 14.1).
type DomainRef struct {
	Team    string
	Domain  string
	Version int64
}

func (r DomainRef) String() string { return AtVersion(NodeName(r.Team, r.Domain), r.Version) }

// Unversioned reports a pin to the domain as the folder holds it.
func (r DomainRef) Unversioned() bool { return r.Version == 0 }

// NodeName is a domain's name with its team, if it has one.
func NodeName(team, domain string) string {
	if team == "" {
		return domain
	}
	return team + "/" + domain
}

// AtVersion is a domain's name at a version; 0 is a document without one.
func AtVersion(name string, v int64) string {
	if v == 0 {
		return name
	}
	return fmt.Sprintf("%s@v%d", name, v)
}

// domainPin is ParseDomainRef for a pin in d: a team's document names a
// version, always.
func (d *Document) domainPin(s string) (DomainRef, bool) {
	r, ok := ParseDomainRef(s)
	if ok && r.Unversioned() && d.Team() != "" {
		return DomainRef{}, false
	}
	return r, ok
}

// ParseDomainRef parses `<team>/<domain>@v<N>`, or `<domain>`.
func ParseDomainRef(s string) (DomainRef, bool) {
	s = strings.TrimSpace(s)
	if ValidDomainName(s) && !uuidRe.MatchString(s) {
		return DomainRef{Domain: s}, true
	}
	m := domainRefRe.FindStringSubmatch(s)
	if m == nil {
		return DomainRef{}, false
	}
	v, err := strconv.ParseInt(m[3], 10, 64)
	if err != nil {
		return DomainRef{}, false
	}
	return DomainRef{Team: m[1], Domain: m[2], Version: v}, true
}

// DomainRef is the `kalka_domain:` reference of a document that is not
// itself a domain document: the first when it names several.
func (d *Document) DomainRef() (DomainRef, bool) {
	refs := d.DomainRefsNamed()
	if len(refs) == 0 {
		return DomainRef{}, false
	}
	return refs[0], true
}

// DomainRefsNamed are the domain pins a top-level blueprint names in
// `kalka_parent:`: one, or several written as a list [a, b] (spec 6.12,
// 6.18). A story names none: it takes its epic's. Malformed items are
// left out.
func (d *Document) DomainRefsNamed() []DomainRef {
	if d.IsDomain() {
		return nil
	}
	var out []DomainRef
	for _, s := range d.ParentItems() {
		if r, ok := d.domainPin(s); ok {
			out = append(out, r)
		}
	}
	return out
}

// DomainList splits a kalka_domain value: one item, or [a, b].
func DomainList(v string) []string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		var out []string
		for _, s := range strings.Split(v[1:len(v)-1], ",") {
			if s = strings.Trim(strings.TrimSpace(s), `"'`); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	if v == "" {
		return nil
	}
	return []string{v}
}

// domainProblems checks the frontmatter of a domain document.
func (d *Document) domainProblems() []Problem {
	if !d.IsDomain() {
		return nil
	}
	var out []Problem
	v := d.get(KeyDomain)
	switch {
	case v == ParentRef:
		out = append(out, NewProblem("F009", d.fm.KeyLine(KeyDomain), "parent is a reserved name (parent#<id> names the parent plan node); choose another domain name"))
	case !domainNameRe.MatchString(v):
		out = append(out, NewProblem("F007", d.fm.KeyLine(KeyDomain), fmt.Sprintf("a domain document needs `kalka_domain:` with a name of lower-case letters, digits and dashes, a subdomain's segments joined by dots, such as library.reservations (have %q)", v)))
	}
	if raw := d.get(KeyParent); raw != "" {
		if pr, ok := d.domainPin(raw); !ok {
			out = append(out, NewProblem("F010", d.fm.KeyLine(KeyParent), fmt.Sprintf("a domain node names its parent as <team>/<domain>@v<N>, such as team-lending/library@v2, or outside a team as <domain> (have %q)", raw)))
		} else if own := pr.Domain == v && (d.Team() == "" || pr.Team == d.Team()); !own && domainNameRe.MatchString(v) && !strings.HasPrefix(v, pr.Domain+".") {
			// A node that names itself is no misnamed subdomain: D003.
			out = append(out, NewProblem("D002", d.fm.KeyLine(KeyDomain), fmt.Sprintf("a subdomain's name starts with its parent's: %s is not under %s; name it %s.<segment>", v, pr.Domain, pr.Domain)))
		}
	}
	if v := d.get(KeyVersion); v != "" && d.DomainVersion() == 0 {
		out = append(out, NewProblem("F008", d.fm.KeyLine(KeyVersion), fmt.Sprintf("`kalka_version:` must be a positive number (have %q)", v)))
	}
	return out
}
