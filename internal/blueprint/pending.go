package blueprint

// Pending implementation (spec 6.21): which plans brought and changed each
// item of a domain, and whether they are built. It is read from the domain's
// review log alone, so a member who does not hold a plan sees what everybody
// sees: the decisions on its proposals, the owner's links, and the
// implemented entries of the plans.

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Entry kinds beside proposal and decision.
const (
	KindImplemented = "implemented"
	KindLinked      = "linked"
)

// PlanRef names a version of a plan: <team>/<kalka_id>@vN.
type PlanRef struct {
	Team    string `json:"team"`
	ID      string `json:"kalka_id"`
	Version int64  `json:"version"`
}

func (p PlanRef) String() string { return fmt.Sprintf("%s/%s@v%d", p.Team, p.ID, p.Version) }

// key is the plan, whatever its version.
func (p PlanRef) key() string { return p.Team + "/" + strings.ToLower(p.ID) }

// Implemented is an implemented entry's body:
//
//	implemented · source:team-lending/<id>@v4
//	withdrawn · source:team-lending/<id>@v5
//	implemented · source:team-lending/<id>@v3 · on:v7
//
// The plan's owner writes the first two, with the plan's version that has the
// mark, or has it no more. On is set when the domain's owner writes it for a
// plan: the domain's version whose release names them, as in a decision.
type Implemented struct {
	Plan      PlanRef `json:"plan"`
	Withdrawn bool    `json:"withdrawn,omitempty"`
	On        int64   `json:"on,omitempty"`
}

// Link is a linked entry's body: the domain's owner says that an item changed
// by hand belongs to a plan, or no longer does.
//
//	linked · L9 · new · on:v4 · source:team-lending/<id>@v3 · owner:olga@example.org
//	linked · L3 · change · base:v4 · on:v4 · source:… · owner:…
//	unlinked · L5 · on:v4
//
// Base is the latest released version with the earlier text. Owner is the
// plan's, who may say that it is implemented.
type Link struct {
	Item     string  `json:"item"`
	Case     string  `json:"case,omitempty"`
	Base     int64   `json:"base,omitempty"`
	On       int64   `json:"on"`
	Plan     PlanRef `json:"plan,omitzero"`
	Owner    string  `json:"owner,omitempty"`
	Unlinked bool    `json:"unlinked,omitempty"`
}

const (
	sourcePat  = `source:([a-z0-9][a-z0-9-]{0,62})/([0-9a-f-]{1,64})@v([1-9][0-9]{0,17})`
	versionPat = `v([1-9][0-9]{0,17})`
)

var (
	implementedRe = regexp.MustCompile(`^(implemented|withdrawn) · ` + sourcePat + `(?: · on:` + versionPat + `)?$`)
	linkedRe      = regexp.MustCompile(`^linked · (\S.*?) · (new|change|retire)(?: · base:` + versionPat + `)? · on:` + versionPat + ` · ` + sourcePat + ` · owner:(\S+@\S+)$`)
	unlinkedRe    = regexp.MustCompile(`^unlinked · (\S.*?) · on:` + versionPat + `$`)
)

func number(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// Body is the entry text.
func (x Implemented) Body() string {
	word := "implemented"
	if x.Withdrawn {
		word = "withdrawn"
	}
	s := word + " · source:" + x.Plan.String()
	if x.On > 0 {
		s += fmt.Sprintf(" · on:v%d", x.On)
	}
	return s
}

// Body is the entry text.
func (l Link) Body() string {
	if l.Unlinked {
		return fmt.Sprintf("unlinked · %s · on:v%d", l.Item, l.On)
	}
	s := "linked · " + l.Item + " · " + l.Case
	if l.Base > 0 {
		s += fmt.Sprintf(" · base:v%d", l.Base)
	}
	return s + fmt.Sprintf(" · on:v%d · source:%s · owner:%s", l.On, l.Plan, l.Owner)
}

// Implemented reads an implemented entry.
func (e *Entry) Implemented() (Implemented, bool) {
	if e == nil || e.Kind != KindImplemented {
		return Implemented{}, false
	}
	m := implementedRe.FindStringSubmatch(strings.TrimSpace(Normalize(e.Body)))
	if m == nil {
		return Implemented{}, false
	}
	return Implemented{Plan: PlanRef{m[2], strings.ToLower(m[3]), number(m[4])}, Withdrawn: m[1] == "withdrawn", On: number(m[5])}, true
}

// Link reads a linked entry.
func (e *Entry) Link() (Link, bool) {
	if e == nil || e.Kind != KindLinked {
		return Link{}, false
	}
	body := strings.TrimSpace(Normalize(e.Body))
	if m := unlinkedRe.FindStringSubmatch(body); m != nil {
		return Link{Item: m[1], On: number(m[2]), Unlinked: true}, true
	}
	m := linkedRe.FindStringSubmatch(body)
	if m == nil || (m[2] == CaseNew) != (m[3] == "") {
		return Link{}, false
	}
	return Link{Item: m[1], Case: m[2], Base: number(m[3]), On: number(m[4]),
		Plan: PlanRef{m[5], strings.ToLower(m[6]), number(m[7])}, Owner: m[8]}, true
}

// NewImplemented builds a signed implemented entry of the domain document d.
func NewImplemented(d *Document, author string, at time.Time, x Implemented, sign Signer) (*Entry, error) {
	return newSigned(d, KindImplemented, author, at, x.Body(), sign)
}

// NewLink builds a signed linked entry of the domain document d.
func NewLink(d *Document, author string, at time.Time, l Link, sign Signer) (*Entry, error) {
	return newSigned(d, KindLinked, author, at, l.Body(), sign)
}

// Brought is one plan that brought, changed or retired an item.
type Brought struct {
	Plan PlanRef `json:"plan"`
	Case string  `json:"case"`
	// Linked: the owner added it by hand and says it belongs to the plan;
	// it is in none of the plan's for blocks.
	Linked bool `json:"linked,omitempty"`
	// Implemented is when that was said of the plan, "" while it was not.
	Implemented string `json:"implemented,omitempty"`
	// before is the domain's version that has the text from before; since the
	// lowest that has this one, 0 when it is not released. text is the item
	// as it was proposed.
	before, since int64
	text          string
	// name is what the plan calls the item, as what the domain does; both
	// empty for a linked one.
	name, as string
}

// Before is the domain's version that has the text from before.
func (b Brought) Before() int64 { return b.before }

// PlanMark is what counts of one plan's implemented entries.
type PlanMark struct {
	Implemented
	At string
	By string
}

// ItemLog is what a domain's review log says of its items.
type ItemLog struct {
	items    map[string][]Brought
	unlinked map[string]bool
	marks    map[string]PlanMark
	// owners are those who may say that a plan is implemented.
	owners map[string][]string
	// Ignored says, by entry id, why a linked or implemented entry does not
	// count.
	Ignored map[string]string
}

// ItemsOf reads the item log of the domain document id over the entries that
// count: its releases, and the others with the states of its proposals. Pure:
// the same entries give the same log in any order of arrival.
//
// A linked entry counts when its author is the owner that the release it
// cites (on:) names; for one item the latest counts. An implemented entry
// counts when its author is that owner likewise, or one the log knows as the
// plan's: who proposed it, or whom a link or a proposal names. For one plan
// the entry with the highest version counts, and of two the later.
func ItemsOf(id string, releases, entries []*Entry) ItemLog {
	l := ItemLog{items: map[string][]Brought{}, unlinked: map[string]bool{}, marks: map[string]PlanMark{}, owners: map[string][]string{}, Ignored: map[string]string{}}
	owner := map[int64]string{}
	var versions []int64
	for _, e := range releases {
		if r, ok := e.Release(); ok && !r.Deleted {
			owner[r.Version] = r.Owner
			versions = append(versions, r.Version)
		}
	}
	slices.Sort(versions)
	after := func(v int64) int64 {
		for _, x := range versions {
			if x > v {
				return x
			}
		}
		return 0
	}
	es := slices.Clone(entries)
	sort.Slice(es, func(i, j int) bool { return es[i].Less(es[j]) })
	byID := map[string]*Entry{}
	for _, e := range es {
		byID[e.ID] = e
	}
	// What happened to the items, in the order it was said.
	type step struct {
		at  *Entry
		key string
		b   Brought
		un  bool
	}
	var steps []step
	for _, s := range ProposalsOf(releases, entries) {
		p := s.Proposal
		if p.Direct {
			continue
		}
		plan := PlanRef{p.SourceTeam, p.SourceID, p.SourceVersion}
		who := s.Author
		if p.SourceOwner != "" {
			who = p.SourceOwner
		}
		l.mayMark(plan, who)
		if s.Decision == nil || p.Found != "" && !strings.EqualFold(s.Decision.Founded, id) {
			continue
		}
		for _, it := range p.Items {
			b := Brought{Plan: plan, Case: it.Case, before: s.Decision.On, since: s.Stamped, text: it.Text}
			as := it.Name
			if p.Found == "" {
				d := s.Decision.Item(it.Name)
				if !d.Adopted {
					continue
				}
				as = d.As
			} else {
				b.since = after(0)
			}
			if _, rest, ok := strings.Cut(b.text, ":"); ok && it.Kind == ItemInvariant && it.Case != CaseRetire {
				b.text = "invariant " + as + ":" + rest // by the domain's name for it
			}
			b.name, b.as = it.Name, as
			steps = append(steps, step{at: byID[s.DecisionID], key: PhraseKey(as), b: b})
		}
	}
	for _, e := range es {
		if e.Kind != KindLinked {
			continue
		}
		k, ok := e.Link()
		switch {
		case !ok || !e.Valid():
			l.Ignored[e.ID] = "it cannot be read"
		case owner[k.On] == "":
			l.Ignored[e.ID] = fmt.Sprintf("version %d is not a release that counts", k.On)
		case !SameEmail(owner[k.On], e.Author):
			l.Ignored[e.ID] = fmt.Sprintf("only %s, the owner version %d names, links an item", owner[k.On], k.On)
		default:
			if !k.Unlinked {
				l.mayMark(k.Plan, k.Owner)
			}
			b := Brought{Plan: k.Plan, Case: k.Case, Linked: true, before: k.Base}
			if k.Base > 0 {
				b.since = after(k.Base)
			}
			steps = append(steps, step{at: e, key: PhraseKey(k.Item), un: k.Unlinked, b: b})
		}
	}
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].at != steps[j].at && steps[i].at.Less(steps[j].at) })
	for _, s := range steps {
		bs := l.items[s.key]
		last := len(bs) - 1
		l.unlinked[s.key] = s.un
		switch {
		case s.un:
			if last >= 0 {
				bs = bs[:last]
			}
		case last >= 0 && bs[last].Linked && s.b.Linked && bs[last].Case == s.b.Case && bs[last].before == s.b.before:
			bs[last] = s.b // the same edit, now of another plan
		default:
			bs = append(bs, s.b)
		}
		l.items[s.key] = bs
	}
	for _, e := range es {
		if e.Kind != KindImplemented {
			continue
		}
		x, ok := e.Implemented()
		switch {
		case !ok || !e.Valid():
			l.Ignored[e.ID] = "it cannot be read"
			continue
		case x.On > 0 && owner[x.On] == "":
			l.Ignored[e.ID] = fmt.Sprintf("version %d is not a release that counts", x.On)
			continue
		case x.On > 0 && !SameEmail(owner[x.On], e.Author):
			l.Ignored[e.ID] = fmt.Sprintf("only %s, the owner version %d names, says this for the domain", owner[x.On], x.On)
			continue
		case x.On == 0 && !l.MayMark(x.Plan, e.Author):
			l.Ignored[e.ID] = "only the plan's owner or the domain's says that it is implemented"
			continue
		}
		if m, ok := l.marks[x.Plan.key()]; !ok || x.Plan.Version >= m.Plan.Version {
			l.marks[x.Plan.key()] = PlanMark{Implemented: x, At: e.Timestamp, By: e.Author}
		}
	}
	for _, bs := range l.items {
		for i, b := range bs {
			// A mark says nothing of what a later version of the plan brought.
			if m, ok := l.marks[b.Plan.key()]; ok && !m.Withdrawn && m.Plan.Version >= b.Plan.Version {
				bs[i].Implemented = m.At
			}
		}
	}
	return l
}

func (l ItemLog) mayMark(p PlanRef, email string) {
	if !l.MayMark(p, email) {
		l.owners[p.key()] = append(l.owners[p.key()], email)
	}
}

// MayMark reports whether the log knows email as the plan's owner.
func (l ItemLog) MayMark(p PlanRef, email string) bool {
	return slices.ContainsFunc(l.owners[p.key()], func(o string) bool { return SameEmail(o, email) })
}

// Knows reports whether the log has anything of the plan: a proposal of it, or
// a linked item. Owners are those it knows as the plan's.
func (l ItemLog) Knows(p PlanRef) bool { return len(l.owners[p.key()]) > 0 }

// Owners are those the log knows as the plan's owner.
func (l ItemLog) Owners(p PlanRef) []string { return l.owners[p.key()] }

// Mark is what counts of the plan's implemented entries.
func (l ItemLog) Mark(p PlanRef) (PlanMark, bool) {
	m, ok := l.marks[p.key()]
	return m, ok
}

// Latest is the highest version of the plan that brought something, 0 for
// none.
func (l ItemLog) Latest(p PlanRef) int64 {
	var v int64
	for _, bs := range l.items {
		for _, b := range bs {
			if b.Plan.key() == p.key() {
				v = max(v, b.Plan.Version)
			}
		}
	}
	return v
}

// FileItems is the item log as the file says, over its releases and without
// the history a transfer brought.
func (d *Document) FileItems() ItemLog {
	rel, rest := d.fileEntries()
	return ItemsOf(d.KalkaID(), rel, rest)
}

// Pending says that an item's text is not what the code keeps yet.
type Pending struct {
	Case string  `json:"case"`
	Plan PlanRef `json:"plan"`
	// Until is the item as it holds until then, in the language's syntax; ""
	// for one that is new. UntilVersion is the domain's version it was read
	// from; the text is missing when that version is not here.
	Until        string `json:"until,omitempty"`
	UntilVersion int64  `json:"until_version,omitempty"`
}

// From are the plans that brought and changed the item name of the domain at
// version at, 0 for the document as it stands, in order.
func (l ItemLog) From(name string, at int64) []Brought {
	var out []Brought
	for _, b := range l.items[PhraseKey(name)] {
		if at == 0 || b.since > 0 && b.since <= at || b.Linked && b.Case == CaseNew {
			out = append(out, b)
		}
	}
	return out
}

// Pending is the state of the item name of the domain at version at, nil when
// nothing is pending. here says whether the document has the item: a retired
// one is pending while it has not, any other while it has. text is a version
// of the domain, nil when it is not here.
func (l ItemLog) Pending(name string, at int64, here bool, text func(v int64) *Document) *Pending {
	bs := l.From(name, at)
	if len(bs) == 0 || l.unlinked[PhraseKey(name)] {
		return nil
	}
	last := bs[len(bs)-1]
	if last.Implemented != "" || here == (last.Case == CaseRetire) {
		return nil
	}
	p := &Pending{Case: last.Case, Plan: last.Plan}
	// Back to the latest text that is built, or that no plan brought.
	for i := len(bs) - 1; i >= 0 && bs[i].Case != CaseNew; i-- {
		before := bs[i].before
		if i > 0 && bs[i-1].Implemented == "" {
			continue
		}
		if i > 0 && !(bs[i-1].since > 0 && bs[i-1].since <= before) && bs[i-1].text != "" {
			// Never released between the two: as it was proposed.
			p.Until = bs[i-1].text
			break
		}
		p.UntilVersion = before
		if d := text(before); d != nil {
			p.Until = d.ItemText(name)
		}
		break
	}
	return p
}

// AdoptedAs are the names the domain gave the item that the plan with the
// kalka_id proposed as name: usually one, none while it is not adopted.
func (l ItemLog) AdoptedAs(plan, name string) []string {
	var out []string
	for _, bs := range l.items {
		for _, b := range bs {
			if b.name == name && strings.EqualFold(b.Plan.ID, plan) && !slices.Contains(out, b.as) {
				out = append(out, b.as)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Names are the items the log knows, by key.
func (l ItemLog) Names() []string {
	var out []string
	for k := range l.items {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Item finds an invariant or a term by its name: its kind, its own name and
// its text in the language's syntax.
func (d *Document) Item(name string) (kind, own, text string, ok bool) {
	for _, v := range d.invariants {
		if v.ID == name {
			return ItemInvariant, v.ID, invariantText(v), true
		}
	}
	k := PhraseKey(name)
	for _, t := range d.glossary {
		if PhraseKey(t.Term) == k {
			return ItemTerm, t.Term, termText(t), true
		}
	}
	for _, v := range d.invariants {
		if PhraseKey(v.ID) == k {
			return ItemInvariant, v.ID, invariantText(v), true
		}
	}
	return "", "", "", false
}

// ItemText is the item's text, "" when the document has none of that name.
func (d *Document) ItemText(name string) string {
	_, _, text, _ := d.Item(name)
	return text
}
