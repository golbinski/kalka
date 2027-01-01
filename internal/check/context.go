package check

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// The agent context (spec 6.18, `kalka context`): what the focus
// document's work needs from the documents of its lens, how current each
// part is, and what is missing. The lens selects the documents; items are
// selected after it, from typed blocks and frontmatter only, and the prose of
// a domain is given whole. The focus's
// own blocks, prose and frontmatter are never repeated: the agent reads
// the document itself.

// Context modes.
const (
	ContextFocused = "focused" // only what the focus's work needs
	ContextFull    = "full"    // every goal, invariant and term on the paths
)

// NotApplicable is the state of a document that has no approval state:
// Personal, a seed, a tombstone.
const NotApplicable = "approval not applicable"

// AuthorityNote heads every context, the same text every time.
var AuthorityNote = []string{
	"Domain terms and invariants are binding at the pinned versions.",
	"An approved blueprint describes an intended change as of its approval; the code may have moved since.",
}

// AgentContext is the context of one document for an agent. Its fields
// are in the order the Markdown prints its sections.
type AgentContext struct {
	Document  string       `json:"document"`
	Mode      string       `json:"mode"`
	Authority []string     `json:"authority"`
	Focus     ContextFocus `json:"focus"`
	Gaps      ContextGaps  `json:"gaps"`
	Goals     []GoalLevel  `json:"goals"`
	// Contracts are the contracts of each trace that uses them.
	Contracts  []ContextContract `json:"contracts,omitempty"`
	Invariants ContextInvariants `json:"invariants"`
	Terms      []ContextTerm     `json:"terms"`
	// TermsLeftOut are the names of the terms on the domain path that are
	// not printed: an agent asks for one with --term.
	TermsLeftOut []string `json:"terms_left_out"`
	// Pending are the items of a domain that is the document itself, and
	// that the code does not keep yet.
	Pending []PendingItem `json:"pending,omitempty"`
	// Prose is the text of the domains outside their typed blocks, the
	// nearest first.
	Prose    []ContextProse `json:"prose"`
	Problems []string       `json:"problems,omitempty"`
	// OtherDomains are those held that the plan does not rest on. namedIn is
	// the plan above whose kalka_parent names the domains, if there is one.
	OtherDomains []OtherDomain `json:"other_domains,omitempty"`
	namedIn      string
	// domains counts those on the paths, with prose or without.
	domains int
	// traces counts the document's, so that one of several is named.
	traces int
}

// ContextContract is what one trace block says must hold between its
// steps, and the invariants its changes put at risk.
type ContextContract struct {
	// Trace counts the document's trace blocks from 1.
	Trace      int                `json:"trace"`
	Title      string             `json:"title,omitempty"`
	Conditions []ContextCondition `json:"conditions"`
	// Assumes are, per lane, the conditions it takes from outside.
	Assumes []bp.Assumption `json:"assumes"`
	// Findings are the trace's divergences of the contract classes.
	Findings []bp.Divergence `json:"findings"`
}

// ContextCondition is a condition with the live steps that name it.
type ContextCondition struct {
	Name       string   `json:"name"`
	Text       string   `json:"text,omitempty"`
	EnsuredBy  []string `json:"ensured_by"`
	RequiredBy []string `json:"required_by"`
	EndedBy    []string `json:"ended_by"`
}

// ContextDoc is a plan document named in the context, with how current it
// is: its approval state and its latest release as the file says.
type ContextDoc struct {
	KalkaID string `json:"kalka_id,omitempty"`
	Title   string `json:"title"`
	Issue   string `json:"issue,omitempty"`
	// State is the approval state in words, or "approval not applicable".
	State    string       `json:"state"`
	Approval *bp.Approval `json:"approval,omitempty"`
	// Released is the latest release's version, 0 when unreleased.
	Released   int64  `json:"released,omitempty"`
	ReleasedAt string `json:"released_at,omitempty"`
	// Domain is a domain focus's name and version, library@v2: it has a
	// version, not an approval.
	Domain string `json:"domain,omitempty"`
}

// ContextFocus is the focus document: its name, state and open items.
type ContextFocus struct {
	ContextDoc
	// Kind is leaf, plan-node, domain or seed.
	Kind string `json:"kind"`
	// Open are its open structural items, as the Graph lists them.
	Open []string `json:"open"`
}

// ContextGaps say what is missing and whose job the rest is.
type ContextGaps struct {
	// NotHere are the plan nodes and domain versions on the paths that
	// are not held, and the references that do not resolve.
	NotHere []string `json:"not_here"`
	// Claims are, for the direct parent and for the focus as a plan node,
	// which other documents claim the goals.
	Claims []ClaimGroup `json:"claims"`
	// Unclaimed are the direct parent's goals nothing claims.
	Unclaimed *UnclaimedGoals `json:"unclaimed,omitempty"`
	// ParentProse is what the direct parent says outside its typed blocks:
	// it belongs to another piece of work, and is not in the context.
	ParentProse *ParentProse `json:"parent_prose,omitempty"`
}

// ClaimGroup is one document's goals with the children that claim them.
type ClaimGroup struct {
	Of ContextDoc `json:"of"`
	// Parent: the goals are the direct parent's (parent#<id>); otherwise
	// the focus's own.
	Parent bool         `json:"parent,omitempty"`
	Goals  []GoalClaims `json:"goals"`
	Others int          `json:"others"`
	// Implemented counts the implemented plans left out: they are not the
	// present state.
	Implemented int            `json:"implemented,omitempty"`
	Looked      bool           `json:"others_looked_for"`
	byKey       []*bp.Document // the children listed
}

// GoalClaims is one goal with the focus's items and the other documents
// that realize it.
type GoalClaims struct {
	Goal string   `json:"goal"`
	Here []string `json:"here,omitempty"`
	Also []Claim  `json:"also"`
	// Implemented counts the implemented plans that realize it too.
	Implemented int `json:"implemented,omitempty"`
}

// Claim is another document's items realizing a goal.
type Claim struct {
	Doc   ContextDoc `json:"doc"`
	Items []string   `json:"items"`
}

// UnclaimedGoals are the direct parent's goals nothing claims, when its
// children were read; LookedFor is false otherwise, with why.
type UnclaimedGoals struct {
	Of        string   `json:"of"`
	LookedFor bool     `json:"looked_for"`
	Why       string   `json:"why,omitempty"`
	Goals     []string `json:"goals"`
}

// GoalLevel is one plan node of the goal chain, from the direct parent up
// to the root.
type GoalLevel struct {
	Doc   ContextDoc    `json:"doc"`
	Goals []ContextGoal `json:"goals"`
	// LeftOut are the ids of its other goals.
	LeftOut []string `json:"left_out"`
}

// ContextGoal is a goal of the chain and what below realizes it.
type ContextGoal struct {
	ID         string   `json:"id"`
	Text       string   `json:"text"`
	Realizes   []string `json:"realizes,omitempty"`
	RealizedBy []string `json:"realized_by,omitempty"`
}

// ContextInvariants are the invariants that bind the focus: the plan
// path's, root first, then each domain path's.
type ContextInvariants struct {
	Plan    []InvariantLine `json:"plan"`
	Domains []DomainPathCtx `json:"domains"`
}

// InvariantLine is one invariant, as the focus names it, with whether the
// focus's steps guard it.
type InvariantLine struct {
	Ref       string   `json:"ref"`
	Of        string   `json:"of"`
	Statement string   `json:"statement"`
	GuardedBy []string `json:"guarded_by,omitempty"`
	// RemovedGuards are the steps guarding it that the plan removes.
	RemovedGuards []string `json:"removed_guards,omitempty"`
	// ChangedBy is the plan node above that changes a domain invariant:
	// Statement is the text it gives.
	ChangedBy string `json:"changed_by,omitempty"`
	// Full context only.
	Why string `json:"why,omitempty"`
	// Kind and For: what a plan's invariant is for the domain (local, new
	// or changed) and the node it is for.
	Kind string `json:"kind,omitempty"`
	For  string `json:"for,omitempty"`
	// Pending: the domain says it, and the code does not keep it yet.
	Pending *Pending `json:"pending,omitempty"`
	// The open plans that want something else of a rule the focus guards.
	WouldBe
}

// DomainPathCtx is one domain path at the pinned versions, root first.
type DomainPathCtx struct {
	Ref   string   `json:"ref"`
	Nodes []string `json:"nodes"`
	// Newer says a newer version of the pinned node changes something the
	// focus uses (the condition of domain-newer).
	Newer      string          `json:"newer,omitempty"`
	Invariants []InvariantLine `json:"invariants"`
}

// ContextTerm is a term of the domain path with the rules that mention
// it.
type ContextTerm struct {
	Ref        string        `json:"ref"`
	Term       string        `json:"term"`
	Definition string        `json:"definition"`
	Aliases    []string      `json:"aliases,omitempty"`
	Forms      []string      `json:"forms,omitempty"`
	See        []string      `json:"see,omitempty"`
	Rules      []bp.TermRule `json:"rules,omitempty"`
	// ChangedBy is the plan node above that changes the term: Definition is
	// the one it gives.
	ChangedBy string `json:"changed_by,omitempty"`
	// Pending: the domain says it, and the code does not do so yet.
	Pending *Pending `json:"pending,omitempty"`
}

// PendingItem is an item of a domain that is the focus itself.
type PendingItem struct {
	Name    string  `json:"name"`
	Pending Pending `json:"pending"`
}

// ctx is one context being built.
type ctx struct {
	c    *AgentContext
	doc  *bp.Document
	o    Options
	lens Lens
	full bool
	// items says what is known of domain items beyond their text.
	items *Standings
}

// Context builds the agent context of doc (file is how it is named):
// focused, or with full every goal, invariant and term on the paths.
func Context(file string, doc *bp.Document, o Options, full bool) AgentContext {
	c := AgentContext{Document: file, Mode: ContextFocused, Authority: slices.Clone(AuthorityNote), Goals: []GoalLevel{},
		Invariants: ContextInvariants{Plan: []InvariantLine{}, Domains: []DomainPathCtx{}}, Terms: []ContextTerm{}, TermsLeftOut: []string{}, Prose: []ContextProse{},
		Gaps: ContextGaps{NotHere: []string{}, Claims: []ClaimGroup{}}}
	if full {
		c.Mode = ContextFull
	}
	x := &ctx{c: &c, doc: doc, o: o, lens: LensOf(doc, o), full: full, items: NewStandings(o.Domains, o.Docs)}
	x.focus(file)
	x.notHere()
	chain := x.goals()
	x.claims(chain)
	x.unclaimed()
	x.contracts()
	x.planInvariants()
	x.domainInvariants()
	x.prose()
	x.others()
	x.terms()
	x.ownPending()
	return c
}

// ownPending are the pending items of a domain that is the focus.
func (x *ctx) ownPending() {
	if !x.doc.IsDomain() {
		return
	}
	add := func(name string) {
		if p := x.items.Of(x.doc, name, 0).Pending; p != nil {
			x.c.Pending = append(x.c.Pending, PendingItem{name, *p})
		}
	}
	for _, v := range x.doc.Invariants() {
		add(v.ID)
	}
	for _, t := range x.doc.Glossary() {
		add(t.Term)
	}
	for _, r := range x.items.Retired(x.doc, 0) {
		x.c.Pending = append(x.c.Pending, PendingItem{r.Name, r.Pending})
	}
}

// docOf names a plan document with how current it is.
func (x *ctx) docOf(d *bp.Document) ContextDoc {
	c := ContextDoc{KalkaID: d.KalkaID(), Title: d.Title(), State: NotApplicable}
	if r, ok := d.Issue(); ok {
		c.Issue = r.String()
	}
	if a := x.o.approval(d); a != nil {
		c.Approval, c.State = a, a.Text()
	}
	if r, at, ok := d.FileRelease(); ok && !r.Deleted {
		c.Released, c.ReleasedAt = r.Version, at
	}
	return c
}

// Name is a document as a heading names it: issue key and title.
func (c ContextDoc) Name() string {
	if k := c.short(); k != "" {
		return k + " " + c.Title
	}
	return c.Title
}

// short is the issue key, or "" when it has none.
func (c ContextDoc) short() string {
	if _, p, ok := strings.Cut(c.Issue, ":"); ok {
		return p
	}
	return ""
}

// Ref is a document as a line refers to it: its issue key, or its title.
func (c ContextDoc) Ref() string {
	if k := c.short(); k != "" {
		return k
	}
	return fmt.Sprintf("%q", c.Title)
}

// Currency is the state with the latest release: "approved v1, released
// v1 at …", "draft, unreleased".
func (c ContextDoc) Currency() string {
	if c.Domain != "" {
		return "domain node " + c.Domain + ", " + c.State
	}
	if c.Released == 0 {
		return c.State + ", unreleased"
	}
	return fmt.Sprintf("%s, released v%d at %s", c.State, c.Released, c.ReleasedAt)
}

func (x *ctx) focus(file string) {
	f := ContextFocus{ContextDoc: x.docOf(x.doc), Kind: "leaf", Open: []string{}}
	switch {
	case x.doc.IsDomain():
		f.Kind = "domain"
		f.State, f.Released, f.ReleasedAt = NotApplicable, 0, ""
		f.Domain = bp.AtVersion(x.doc.DomainName(), x.doc.DomainVersion())
	case x.doc.IsSeed():
		f.Kind = "seed"
	case hasGoal(x.doc):
		f.Kind = "plan-node"
	}
	g := BuildGraph(file, x.doc, GraphOptions{Options: x.o})
	for _, it := range g.Open {
		if it.Card == g.Focus {
			f.Open = append(f.Open, it.Text)
		}
	}
	x.c.Focus = f
}

// parent is the direct parent when it is held, else nil.
func (x *ctx) parent() *bp.Document {
	l := x.lens
	if l.Cycle || len(l.Plan) == 0 || !strings.EqualFold(l.Plan[len(l.Plan)-1].KalkaID(), x.doc.PlanParent()) {
		return nil
	}
	return l.Plan[len(l.Plan)-1]
}

// searched reports whether the scope was read beyond the files given
// (the condition of plans-not-here), so a child not found is not there.
func (x *ctx) searched() bool {
	if x.o.Docs == nil {
		return false
	}
	if s, ok := x.o.Docs.(Searcher); ok {
		return s.Searched()
	}
	return true
}

// personal reports a document of no team: never listed as a sibling, and
// a focus in Personal gets no sibling lines.
func personal(d *bp.Document) bool { return d.Team() == "" }

func (x *ctx) notHere() {
	l := x.lens
	if l.Missing != "" {
		if len(l.Plan) == 0 {
			x.gap("the parent plan node %s (kalka_parent)", l.Missing)
		} else {
			x.gap("plan node %s, the parent of %s", l.Missing, x.docOf(l.Plan[0]).Ref())
		}
	}
	if l.Cycle {
		x.c.Problems = append(x.c.Problems, "kalka_parent leads back to the document; the plan path stops there")
	}
	for _, p := range l.Domains.Paths {
		if p.Missing != nil {
			x.gap("domain version %s", p.Missing.String())
		}
		if p.Cycle {
			x.c.Problems = append(x.c.Problems, "the domain pins of "+p.Ref.Domain+" lead back; the domain path stops there")
		}
	}
	if x.doc.IsDomain() {
		return
	}
	// parent#<id> realized, affected or guarded that does not resolve.
	if parent := x.parent(); parent != nil && l.Missing == "" && !l.Cycle {
		for _, c := range x.doc.GoalClaims() {
			if ref, ok := bp.ParseInvRef(c.Ref); ok && ref.IsParent() && GoalAbove(l.Plan, ref.ID) == nil {
				x.gap("%s, which %s realizes, is not a goal of %s or a plan node above it", c.Ref, c.ID, x.docOf(parent).Ref())
			}
		}
	}
	if l.Missing == "" && !l.Cycle && len(l.Plan) > 0 {
		for _, a := range x.doc.ParentRefs() {
			if !slices.ContainsFunc(l.Plan, func(d *bp.Document) bool { return d.Invariant(a.Ref.ID) != nil }) {
				x.gap("%s, which the document names, is not an invariant on the plan path", a.Text)
			}
		}
	}
	if l.Domains.top != nil && l.Domains.Complete() {
		for _, a := range x.doc.DomainRefs() {
			n, amb := l.Domains.Lookup(a.Ref.Team, a.Ref.Domain)
			switch {
			case amb != nil:
				x.gap("%s", ambiguous(a.Text, amb, a.Ref.ID))
			case n == nil:
				x.gap("%s: %s is not on the domain path", a.Text, a.Ref.Domain)
			case n.Invariant(a.Ref.ID) == nil:
				x.gap("%s: %s has no invariant %s", a.Text, bp.AtVersion(n.DomainName(), n.DomainVersion()), a.Ref.ID)
			}
		}
	}
}

func (x *ctx) gap(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	if !slices.Contains(x.c.Gaps.NotHere, s) {
		x.c.Gaps.NotHere = append(x.c.Gaps.NotHere, s)
	}
}

// goals builds the chain from the direct parent up to the root: the goals
// the focus realizes, and upwards the goals those realize. It returns the
// ids selected at the direct parent with the focus's items realizing them.
func (x *ctx) goals() map[string][]string {
	path := x.lens.Plan
	if x.doc.IsDomain() || x.parent() == nil {
		return nil
	}
	// want[i] are the ids selected at path[i], with what realizes them.
	want := make([]map[string][]string, len(path))
	for i := range want {
		want[i] = map[string][]string{}
	}
	top := len(path) - 1
	// above is the level parent#<id> resolves to from below level i.
	above := func(i int, id string) int {
		for k := i - 1; k >= 0; k-- {
			if path[k].Goal(id) != nil {
				return k
			}
		}
		return -1
	}
	here := map[string][]string{}
	for _, c := range x.doc.GoalClaims() {
		if ref, ok := bp.ParseInvRef(c.Ref); ok && ref.IsParent() {
			if k := above(top+1, ref.ID); k >= 0 {
				want[k][ref.ID] = append(want[k][ref.ID], c.ID+" realizes "+c.Ref)
				if k == top {
					here[ref.ID] = append(here[ref.ID], c.ID)
				}
			}
		}
	}
	for i := top; i >= 0; i-- {
		d := path[i]
		lv := GoalLevel{Doc: x.docOf(d), Goals: []ContextGoal{}, LeftOut: []string{}}
		// A selected goal selects the goals it realizes: of its own
		// document, until nothing is added, and parent#<id> above.
		for grown := true; grown; {
			grown = false
			for _, g := range d.Goals() {
				if _, ok := want[i][g.ID]; !ok && !x.full {
					continue
				}
				for _, r := range g.Realizes {
					ref, ok := bp.ParseInvRef(r)
					if !ok {
						continue
					}
					switch {
					case ref.Domain == "" && d.Goal(ref.ID) != nil:
						if _, had := want[i][ref.ID]; !had {
							grown = true
						}
						if by := lv.Doc.Ref() + " " + g.ID + " realizes " + r; !slices.Contains(want[i][ref.ID], by) {
							want[i][ref.ID] = append(want[i][ref.ID], by)
						}
					case ref.IsParent():
						if k := above(i, ref.ID); k >= 0 {
							if by := lv.Doc.Ref() + " " + g.ID + " realizes " + r; !slices.Contains(want[k][ref.ID], by) {
								want[k][ref.ID] = append(want[k][ref.ID], by)
							}
						}
					}
				}
			}
		}
		for _, g := range d.Goals() {
			by, ok := want[i][g.ID]
			if !ok && !x.full {
				lv.LeftOut = append(lv.LeftOut, g.ID)
				continue
			}
			lv.Goals = append(lv.Goals, ContextGoal{ID: g.ID, Text: g.Text, Realizes: g.Realizes, RealizedBy: by})
		}
		x.c.Goals = append(x.c.Goals, lv)
	}
	return here
}

// claims lists, under each selected goal of the direct parent, the other
// children that claim it, and for a plan node its own goals' claims by its
// children. A Personal document is never listed, and a focus in Personal
// gets no such lines.
func (x *ctx) claims(here map[string][]string) {
	if x.doc.IsDomain() || personal(x.doc) {
		return
	}
	looked := x.searched()
	if parent := x.parent(); parent != nil && len(here) > 0 && x.o.Docs != nil {
		grp := ClaimGroup{Of: x.docOf(parent), Parent: true, Goals: []GoalClaims{}, Looked: looked}
		sibs, done := x.teamChildren(parent)
		grp.Implemented = len(done)
		for _, g := range parent.Goals() {
			ids, ok := here[g.ID]
			if !ok {
				continue
			}
			grp.Goals = append(grp.Goals, x.goalClaims(&grp, bp.ParentRef+"#"+g.ID, g.ID, ids, sibs, done))
		}
		grp.Others = len(sibs) - len(grp.byKey)
		x.c.Gaps.Claims = append(x.c.Gaps.Claims, grp)
	}
	if hasGoal(x.doc) && x.o.Docs != nil && x.doc.KalkaID() != "" {
		kids, done := x.teamChildren(x.doc)
		if len(kids)+len(done) == 0 {
			return
		}
		grp := ClaimGroup{Of: x.c.Focus.ContextDoc, Goals: []GoalClaims{}, Implemented: len(done), Looked: looked}
		for _, g := range x.doc.Goals() {
			var own []string
			for _, c := range x.doc.GoalClaims() {
				if c.Ref == g.ID {
					own = append(own, c.ID)
				}
			}
			gc := x.goalClaims(&grp, g.ID, g.ID, own, kids, done)
			if len(gc.Also) > 0 || gc.Implemented > 0 {
				grp.Goals = append(grp.Goals, gc)
			}
		}
		grp.Others = len(kids) - len(grp.byKey)
		x.c.Gaps.Claims = append(x.c.Gaps.Claims, grp)
	}
}

// teamChildren are d's children in the focus's team, without the focus, and
// apart those implemented: an old plan is not the present state.
func (x *ctx) teamChildren(d *bp.Document) (out, implemented []*bp.Document) {
	for _, c := range children(x.o.Docs, d.KalkaID()) {
		if c == x.doc || strings.EqualFold(c.KalkaID(), x.doc.KalkaID()) {
			continue
		}
		if c.IsDomain() || personal(c) || !strings.EqualFold(c.Team(), x.doc.Team()) {
			continue
		}
		if _, done := c.Implemented(); done {
			implemented = append(implemented, c)
			continue
		}
		out = append(out, c)
	}
	return out, implemented
}

func (x *ctx) goalClaims(grp *ClaimGroup, name, id string, here []string, kids, done []*bp.Document) GoalClaims {
	gc := GoalClaims{Goal: name, Here: here, Also: []Claim{}}
	for _, k := range kids {
		items := claimsOf(k, id)
		if len(items) == 0 {
			continue
		}
		gc.Also = append(gc.Also, Claim{Doc: x.docOf(k), Items: items})
		if !slices.Contains(grp.byKey, k) {
			grp.byKey = append(grp.byKey, k)
		}
	}
	for _, k := range done {
		if len(claimsOf(k, id)) > 0 {
			gc.Implemented++
		}
	}
	return gc
}

func implementedPlans(n int) string {
	if n == 1 {
		return "1 implemented plan"
	}
	return fmt.Sprintf("%d implemented plans", n)
}

// claimsOf are the items of a child that realize its parent's goal id.
func claimsOf(child *bp.Document, id string) (items []string) {
	for _, c := range child.GoalClaims() {
		if c.Ref == bp.ParentRef+"#"+id && !slices.Contains(items, c.ID) {
			items = append(items, c.ID)
		}
	}
	return items
}

// unclaimed are the direct parent's goals nothing claims, only when its
// children were read.
func (x *ctx) unclaimed() {
	if x.doc.IsDomain() || x.doc.PlanParent() == "" || x.lens.Cycle {
		return
	}
	u := &UnclaimedGoals{Goals: []string{}}
	parent := x.parent()
	switch {
	case parent == nil:
		u.Of, u.Why = "the parent", "the parent is not here"
	case !x.searched():
		u.Of, u.Why = x.docOf(parent).Ref(), "only the files given were read"
	default:
		u.Of, u.LookedFor = x.docOf(parent).Ref(), true
		for _, n := range goalTree(parent, x.o.Docs) {
			if n.State == GoalUnclaimed {
				u.Goals = append(u.Goals, bp.ParentRef+"#"+n.ID)
			}
		}
		if b := brokenTraces(parent, x.o.Docs); len(u.Goals) > 0 && len(b) > 0 {
			u.LookedFor, u.Goals = false, []string{}
			u.Why = fmt.Sprintf("a trace of %s has an error", x.docOf(b[0]).Ref())
		}
	}
	x.c.Gaps.Unclaimed = u
}

// contracts lists, per trace that uses them, the conditions, what each
// lane assumes and the findings about them.
func (x *ctx) contracts() {
	traces := x.doc.Traces()
	x.c.traces = len(traces)
	if !slices.ContainsFunc(traces, func(t bp.Trace) bool { return t.UsesContracts() }) {
		return
	}
	k := contractsIn(x.doc, x.lens.Domains, GlossaryOf(x.doc, x.lens.Domains), x.o.Docs)
	for i := range traces {
		t := &traces[i]
		if !t.Valid() || !t.UsesContracts() {
			continue
		}
		tc := ContextContract{Trace: t.Index + 1, Title: t.Title, Conditions: []ContextCondition{}, Assumes: append([]bp.Assumption{}, t.Assumes...), Findings: []bp.Divergence{}}
		for _, c := range t.Conditions {
			cc := ContextCondition{Name: c.Name, Text: c.Text, EnsuredBy: []string{}, RequiredBy: []string{}, EndedBy: []string{}}
			for _, n := range t.Nodes {
				if n.Live() && slices.Contains(n.Ensures, c.Name) {
					cc.EnsuredBy = append(cc.EnsuredBy, n.ID)
				}
				if n.Live() && slices.Contains(n.Requires, c.Name) {
					cc.RequiredBy = append(cc.RequiredBy, n.ID)
				}
				if n.Live() && slices.Contains(n.Ends, c.Name) {
					cc.EndedBy = append(cc.EndedBy, n.ID)
				}
			}
			if len(cc.EnsuredBy)+len(cc.RequiredBy)+len(cc.EndedBy) > 0 {
				tc.Conditions = append(tc.Conditions, cc)
			}
		}
		for _, d := range k.divs[i] {
			if d.OfContracts() {
				tc.Findings = append(tc.Findings, d)
			}
		}
		x.c.Contracts = append(x.c.Contracts, tc)
	}
}

// marks say which steps of the focus guard an invariant, and whether the
// focus changes it, in a block for its node.
func (x *ctx) marks(l *InvariantLine) {
	ref, _ := bp.ParseInvRef(l.Ref)
	up, by := x.lens.Domains.changedAbove(ref)
	if up != nil {
		l.Statement, l.ChangedBy = up.Statement, x.docOf(by).Ref()
		if x.full {
			l.Why = up.Why
		}
	}
	own := x.doc.ItemFor(ref)
	if own != nil {
		l.Kind, l.For = bp.ItemChanged, own.For
	}
	names := func(g string) bool {
		r, _ := bp.ParseInvRef(g)
		if up != nil && r == (bp.InvRef{Domain: bp.ParentRef, ID: up.ID}) {
			return x.invariantAbove(up.ID) == by // the plan above that changes it
		}
		return r == ref || own != nil && (r == bp.InvRef{ID: own.ID} || x.doc.ItemFor(r) == own)
	}
	for _, t := range x.doc.Traces() {
		for _, n := range t.Nodes {
			for _, g := range n.Guards {
				by := &l.GuardedBy
				if !n.Live() {
					by = &l.RemovedGuards
				}
				if names(g) && !slices.Contains(*by, n.ID) {
					*by = append(*by, n.ID)
				}
			}
		}
	}
}

// invariantAbove is the plan node that parent#<id> names: the nearest one
// with an invariant of this name.
func (x *ctx) invariantAbove(id string) *bp.Document {
	for _, d := range slices.Backward(x.lens.Plan) {
		if d.Invariant(id) != nil {
			return d
		}
	}
	return nil
}

func norm(ref string) string {
	if r, ok := bp.ParseInvRef(ref); ok {
		return r.String()
	}
	return ref
}

func (x *ctx) line(ref, of string, v bp.Invariant) InvariantLine {
	l := InvariantLine{Ref: ref, Of: of, Statement: v.Statement}
	if x.full {
		l.Why = v.Why
	}
	x.marks(&l)
	return l
}

func (x *ctx) planInvariants() {
	if x.doc.IsDomain() {
		return
	}
	for _, d := range x.lens.Plan {
		for _, v := range d.Invariants() {
			if v.For != "" && ItemKind(v, x.lens.Domains) == bp.ItemChanged {
				continue // it stands under its domain, with this text
			}
			l := x.line(bp.ParentRef+"#"+v.ID, x.docOf(d).Ref(), v)
			if x.full && v.For != "" {
				l.Kind, l.For = ItemKind(v, domainContext(d, x.o.Domains, x.o.Docs)), v.For
			}
			x.c.Invariants.Plan = append(x.c.Invariants.Plan, l)
		}
	}
}

func (x *ctx) domainInvariants() {
	if !x.doc.IsDomain() && len(x.lens.Domains.Paths) == 0 {
		return
	}
	g := GlossaryOf(x.doc, x.lens.Domains)
	shown := map[string]bool{}
	for i, p := range x.lens.Domains.Paths {
		ref := p.Ref.String()
		if x.doc.IsDomain() {
			ref = bp.AtVersion(x.doc.DomainName(), x.doc.DomainVersion())
		}
		dp := DomainPathCtx{Ref: ref, Nodes: []string{}, Invariants: []InvariantLine{}}
		for i, n := range p.Nodes {
			if x.doc.IsDomain() && n.DomainName() == x.doc.DomainName() {
				continue // the focus itself
			}
			label := x.lens.Domains.label(p.Refs[i].Team, n.DomainName())
			k := bp.AtVersion(label, n.DomainVersion())
			if at, superseded := x.lens.Domains.readAt(p, i); superseded {
				// Its invariants are printed at the version read.
				dp.Nodes = append(dp.Nodes, fmt.Sprintf("%s (read at v%d)", k, at.DomainVersion()))
				continue
			}
			dp.Nodes = append(dp.Nodes, k)
			if shown[k] {
				continue
			}
			shown[k] = true
			for _, v := range n.Invariants() {
				l := x.line(label+"#"+v.ID, k, v)
				l.Pending = x.items.Of(n, v.ID, n.DomainVersion()).Pending
				if len(l.GuardedBy) > 0 && !x.doc.IsDomain() {
					l.WouldBe = x.items.WouldBe(n, v.ID, l.Statement, Held{Doc: x.doc, Docs: x.o.Docs})
				}
				dp.Invariants = append(dp.Invariants, l)
			}
		}
		if !x.doc.IsDomain() && x.o.Domains != nil {
			if latest := x.o.Domains.Latest(p.Ref.Team, p.Ref.Domain); !p.Ref.Unversioned() && latest > p.Ref.Version {
				newer := x.o.Domains.Version(p.Ref.Team, p.Ref.Domain, latest)
				if what := touched(x.doc, p.Ref.Team, x.lens.Domains.node(i), newer, g); len(what) > 0 {
					dp.Newer = fmt.Sprintf("newer version available: v%d of %s/%s %s; the plan uses it", latest, p.Ref.Team, p.Ref.Domain, strings.Join(what, "; it also "))
				}
			}
		}
		x.c.Invariants.Domains = append(x.c.Invariants.Domains, dp)
	}
}

// pathTerms are the terms the focus is read against: those of its domain
// paths and plans; for a domain document, its ancestors' only. For a plan
// that rests on no domain, those of the plan nodes above it: its own
// glossary stays in its file.
func (x *ctx) pathTerms() []bp.Term {
	if !x.doc.IsDomain() && len(x.lens.Domains.Paths) == 0 {
		terms := planTerms(x.lens.Domains.Plan, map[string]bool{})
		addRules(terms, x.doc, x.lens.Domains)
		return terms
	}
	g := GlossaryOf(x.doc, x.lens.Domains)
	if g.State != GlossaryHeld {
		return nil
	}
	var out []bp.Term
	for _, t := range g.Terms {
		if x.doc.IsDomain() && t.Domain == x.doc.DomainName() {
			continue
		}
		out = append(out, t)
	}
	return out
}

// terms selects the terms used: those Document.TermUses finds in the
// focus (and, for a domain document, in its own glossary), then one more
// pass over the inherited statements and the prose printed, so none of them
// arrives with a term undefined. A qualified use selects its domain's term; an
// unqualified one every term written that way.
func (x *ctx) terms() {
	terms := x.pathTerms()
	if len(terms) == 0 {
		return
	}
	m := bp.NewMatcher(terms)
	used := make([]bool, len(terms))
	pick := func(surface, qualifier string, term int) {
		k := bp.PhraseKey(surface)
		hit := false
		for j, t := range terms {
			if !namedBy(t, k) {
				continue
			}
			if qualifier == "" || t.From(qualifier) {
				used[j], hit = true, true
			}
		}
		if !hit {
			used[term] = true
		}
	}
	for _, u := range x.doc.TermUses(m) {
		pick(u.Surface, u.Qualifier, u.Term)
	}
	match := func(s string) {
		for _, mt := range m.Match(s) {
			pick(s[mt.Start:mt.End], bp.Qualifier(s, mt.Start), mt.Term)
		}
	}
	if x.doc.IsDomain() {
		for _, t := range x.doc.Glossary() {
			match(t.Definition)
		}
	}
	for _, lv := range x.c.Goals {
		for _, g := range lv.Goals {
			match(g.Text)
		}
	}
	for _, l := range x.c.Invariants.Plan {
		match(l.Statement)
	}
	for _, dp := range x.c.Invariants.Domains {
		for _, l := range dp.Invariants {
			match(l.Statement)
		}
	}
	for _, p := range x.c.Prose {
		m.MatchProse(p.Text, pick)
	}
	for i, t := range terms {
		if x.doc.IsDomain() {
			// Its own rules are in its own file.
			t.Rules = slices.DeleteFunc(slices.Clone(t.Rules), func(r bp.TermRule) bool { return !strings.Contains(r.Ref, "#") })
		}
		if used[i] || x.full {
			ct := x.termOf(t)
			ct.Pending = x.pendingTerm(t)
			x.c.Terms = append(x.c.Terms, ct)
		} else if !slices.Contains(x.c.TermsLeftOut, t.Term) {
			x.c.TermsLeftOut = append(x.c.TermsLeftOut, t.Term)
		}
	}
}

func termOf(t bp.Term) ContextTerm {
	ref := t.Term // a plan's own
	if t.Domain != "" {
		ref = t.Domain + "#" + ref
	}
	return ContextTerm{Ref: ref, Term: t.Term, Definition: t.Definition, Aliases: t.Aliases, Rules: t.Rules}
}

// termOf is a term as the context gives it: as a plan node above changes it.
func (x *ctx) termOf(t bp.Term) ContextTerm {
	ct := termOf(t)
	if t.Domain != "" {
		if up, by := x.lens.Domains.termAbove(t.Domain, t.Term); up != nil {
			t.Forms, t.See = up.Forms, up.See
			ct.Definition, ct.Aliases, ct.ChangedBy = up.Definition, up.Aliases, x.docOf(by).Ref()
		}
	}
	if x.c == nil { // one term alone has them too
		ct.Forms, ct.See = t.Forms, t.See
	}
	return ct
}

// pendingTerm is whether a domain's term is pending implementation.
func (x *ctx) pendingTerm(t bp.Term) *Pending {
	if t.Domain == "" {
		return nil
	}
	n, _ := x.lens.Domains.LookupNode(t.Domain)
	if n == nil || n == x.doc {
		return nil
	}
	return x.items.Of(n, t.Term, n.DomainVersion()).Pending
}

// TermContext is one term doc is read against, its domain path's or a
// plan's, named by the term, a
// form or an alias, qualified or not (--term): its definition, forms,
// aliases and see, and the invariants that narrow it.
func TermContext(doc *bp.Document, o Options, name string) (ContextTerm, error) {
	x := &ctx{doc: doc, o: o, lens: LensOf(doc, o), items: NewStandings(o.Domains, o.Docs)}
	terms := x.pathTerms()
	if !doc.IsDomain() && len(x.lens.Domains.Paths) == 0 {
		terms = GlossaryOf(doc, x.lens.Domains).Terms // the plan's
	}
	if len(terms) == 0 {
		return ContextTerm{}, errors.New("no domain path of the document is here, and no plan on its path defines a term, so there is none to ask for")
	}
	q, word, ok := strings.Cut(name, "#")
	if !ok {
		q, word = "", name
	}
	k := bp.PhraseKey(word)
	var hits []bp.Term
	for _, t := range terms {
		if q != "" && !t.From(q) {
			continue
		}
		if namedBy(t, k) {
			hits = append(hits, t)
		}
	}
	switch len(hits) {
	case 0:
		return ContextTerm{}, fmt.Errorf("no term %q on the domain path or in the plan", name)
	case 1:
	default:
		var refs []string
		for _, h := range hits {
			refs = append(refs, termOf(h).Ref)
		}
		return ContextTerm{}, fmt.Errorf("%q is a term of more than one domain; ask for %s", name, strings.Join(refs, " or "))
	}
	t := x.termOf(hits[0])
	t.Pending = x.pendingTerm(hits[0])
	return t, nil
}

// TermMarkdown is one term as `kalka context --term` prints it.
func TermMarkdown(t ContextTerm) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Term %s\n\n", t.Ref)
	if strings.Contains(t.Ref, "#") {
		b.WriteString(AuthorityNote[0] + "\n\n")
	}
	fmt.Fprintf(&b, "%s: %s\n\n", t.Term, t.Definition)
	if t.Pending != nil {
		fmt.Fprintf(&b, "- %s\n", t.Pending.Text())
	}
	if t.ChangedBy != "" {
		fmt.Fprintf(&b, "- as %s changes it\n", t.ChangedBy)
	}
	if len(t.Forms) > 0 {
		fmt.Fprintf(&b, "- form: %s\n", strings.Join(t.Forms, ", "))
	}
	if len(t.Aliases) > 0 {
		fmt.Fprintf(&b, "- alias: %s\n", strings.Join(t.Aliases, ", "))
	}
	if len(t.See) > 0 {
		fmt.Fprintf(&b, "- see: %s\n", strings.Join(t.See, ", "))
	}
	if len(t.Rules) == 0 {
		b.WriteString("- no invariant on the path mentions it\n")
	} else {
		b.WriteString("- invariants that mention it:\n")
	}
	for _, r := range t.Rules {
		note := ""
		if r.Changed {
			note = " (as the plan changes it)"
		}
		fmt.Fprintf(&b, "  - %s: %s%s\n", r.Ref, r.Statement, note)
	}
	return b.String()
}

// Markdown is the context as text an agent reads, in a fixed order:
// the authority note, the focus, gaps and boundaries, the goal chain,
// invariants, terms, the prose of the domains.
func (c AgentContext) Markdown() string {
	var b strings.Builder
	b.WriteString("# Agent context\n\n")
	for _, l := range c.Authority {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n")

	f := c.Focus
	fmt.Fprintf(&b, "## Focus: %s\n\n", f.Name())
	fmt.Fprintf(&b, "%s. Read the document itself for its own goals, trace, invariants and prose.\n\n", capital(f.Currency()))
	if len(f.Open) == 0 {
		b.WriteString("Open items: none.\n\n")
	} else {
		b.WriteString("Open items:\n\n")
		for _, o := range f.Open {
			fmt.Fprintf(&b, "- %s\n", o)
		}
		b.WriteString("\n")
	}
	for _, p := range c.Problems {
		fmt.Fprintf(&b, "Note: %s.\n\n", p)
	}

	b.WriteString("## Gaps and boundaries\n\n")
	if len(c.Gaps.NotHere) == 0 {
		b.WriteString("- Not here: nothing; every document on the paths is held.\n")
	}
	for _, s := range c.Gaps.NotHere {
		fmt.Fprintf(&b, "- Not here: %s.\n", s)
	}
	for _, g := range c.Gaps.Claims {
		whose := "the goals of " + g.Of.Ref() + " (the parent)"
		if !g.Parent {
			whose = "this document's goals"
		}
		fmt.Fprintf(&b, "- Claims on %s:\n", whose)
		for _, gc := range g.Goals {
			var parts []string
			if len(gc.Here) > 0 {
				who := "this document"
				if !g.Parent {
					who = "its own goals and steps"
				}
				parts = append(parts, fmt.Sprintf("claimed by %s (%s)", who, strings.Join(gc.Here, ", ")))
			}
			for _, a := range gc.Also {
				verb := "also claimed by"
				if !g.Parent && len(parts) == 0 {
					verb = "claimed by"
				}
				parts = append(parts, fmt.Sprintf("%s %s %s (%s)", verb, a.Doc.Ref(), strings.Join(a.Items, ", "), a.Doc.State))
			}
			if gc.Implemented > 0 {
				verb := "also claimed by"
				if len(parts) == 0 {
					verb = "claimed by"
				}
				parts = append(parts, verb+" "+implementedPlans(gc.Implemented))
			}
			if g.Parent && len(gc.Also)+gc.Implemented == 0 {
				parts = append(parts, "no other child claims it")
			}
			fmt.Fprintf(&b, "  - %s: %s.\n", gc.Goal, strings.Join(parts, "; "))
		}
		of := g.Of.Ref()
		if !g.Parent {
			of = "this document"
		}
		switch {
		case !g.Looked:
			fmt.Fprintf(&b, "  - Other children of %s: not looked for.\n", of)
		case g.Others == 0:
			fmt.Fprintf(&b, "  - No other children of %s.\n", of)
		case g.Others == 1:
			fmt.Fprintf(&b, "  - 1 other child of %s.\n", of)
		default:
			fmt.Fprintf(&b, "  - %d other children of %s.\n", g.Others, of)
		}
		if g.Implemented > 0 {
			fmt.Fprintf(&b, "  - %s below %s left out: built, and not the present state.\n", implementedPlans(g.Implemented), of)
		}
	}
	if u := c.Gaps.Unclaimed; u != nil {
		switch {
		case !u.LookedFor:
			fmt.Fprintf(&b, "- Unclaimed goals of %s: not looked for (%s).\n", u.Of, u.Why)
		case len(u.Goals) == 0:
			fmt.Fprintf(&b, "- Unclaimed goals of %s: none.\n", u.Of)
		default:
			fmt.Fprintf(&b, "- Unclaimed goals of %s: %s.\n", u.Of, strings.Join(u.Goals, ", "))
		}
	}
	c.writeProseGaps(&b)
	c.writeOthers(&b)
	b.WriteString("\n")

	if len(c.Goals) > 0 {
		b.WriteString("## Goal chain\n\n")
		for i, l := range c.Goals {
			rel := "parent"
			if i > 0 {
				rel = "above " + c.Goals[i-1].Doc.Ref()
			}
			fmt.Fprintf(&b, "### %s (%s)\n\n%s.\n\n", l.Doc.Name(), rel, capital(l.Doc.Currency()))
			for _, g := range l.Goals {
				fmt.Fprintf(&b, "- goal %s: %s", g.ID, g.Text)
				var rs []string
				for _, r := range g.Realizes {
					rs = append(rs, "realizes "+r)
				}
				rs = append(rs, g.RealizedBy...)
				if len(rs) > 0 {
					fmt.Fprintf(&b, " (%s)", strings.Join(rs, "; "))
				}
				b.WriteString("\n")
			}
			if len(l.LeftOut) > 0 {
				fmt.Fprintf(&b, "- Left out: %s.\n", strings.Join(l.LeftOut, ", "))
			}
			b.WriteString("\n")
		}
	}

	c.writeContracts(&b)

	inv := c.Invariants
	if len(inv.Plan) > 0 || len(inv.Domains) > 0 {
		b.WriteString("## Invariants\n\n")
		if len(inv.Plan) > 0 {
			b.WriteString("### Plan path\n\n")
			for _, l := range inv.Plan {
				writeInvariant(&b, l, true)
			}
			b.WriteString("\n")
		}
		for _, d := range inv.Domains {
			fmt.Fprintf(&b, "### Domain path %s\n\n", d.Ref)
			if len(d.Nodes) > 0 {
				fmt.Fprintf(&b, "Pinned: %s.\n", strings.Join(d.Nodes, ", "))
			}
			if d.Newer != "" {
				fmt.Fprintf(&b, "%s.\n", capital(d.Newer))
			}
			b.WriteString("\n")
			for _, l := range d.Invariants {
				writeInvariant(&b, l, false)
			}
			if len(d.Invariants) > 0 {
				b.WriteString("\n")
			}
		}
	}

	if len(c.Pending) > 0 {
		b.WriteString("## Not in the code yet\n\n")
		for _, p := range c.Pending {
			fmt.Fprintf(&b, "- %s: %s\n", p.Name, p.Pending.Text())
		}
		b.WriteString("\n")
	}

	if len(c.Terms) > 0 || len(c.TermsLeftOut) > 0 {
		b.WriteString("## Terms used\n\n")
		for _, t := range c.Terms {
			fmt.Fprintf(&b, "- %s: %s", t.Ref, t.Definition)
			if len(t.Aliases) > 0 {
				fmt.Fprintf(&b, " (alias: %s)", strings.Join(t.Aliases, ", "))
			}
			if t.Pending != nil {
				fmt.Fprintf(&b, " (%s)", t.Pending.Text())
			}
			if t.ChangedBy != "" {
				fmt.Fprintf(&b, " (as %s changes it)", t.ChangedBy)
			}
			b.WriteString("\n")
		}
		if len(c.Terms) > 0 {
			b.WriteString("\n")
		}
		left := "none"
		if len(c.TermsLeftOut) > 0 {
			left = strings.Join(c.TermsLeftOut, ", ")
		}
		fmt.Fprintf(&b, "Terms left out: %s. Ask for one with `kalka context %s --term <name>`.\n", left, c.Document)
	}
	c.writeProse(&b)
	return b.String()
}

func (c AgentContext) writeContracts(b *strings.Builder) {
	if len(c.Contracts) == 0 {
		return
	}
	b.WriteString("## Contracts of the trace\n\n")
	for _, t := range c.Contracts {
		if c.traces > 1 {
			fmt.Fprintf(b, "### Trace %d", t.Trace)
			if t.Title != "" {
				fmt.Fprintf(b, ": %s", t.Title)
			}
			b.WriteString("\n\n")
		}
		for _, k := range t.Conditions {
			b.WriteString("- " + k.Name)
			if k.Text != "" {
				b.WriteString(": " + k.Text)
			}
			var by []string
			if len(k.EnsuredBy) > 0 {
				by = append(by, "ensured by "+strings.Join(k.EnsuredBy, ", "))
			}
			if len(k.RequiredBy) > 0 {
				by = append(by, "required by "+strings.Join(k.RequiredBy, ", "))
			}
			if len(k.EndedBy) > 0 {
				by = append(by, "ended by "+strings.Join(k.EndedBy, ", "))
			}
			fmt.Fprintf(b, " (%s)\n", strings.Join(by, "; "))
		}
		for _, a := range t.Assumes {
			fmt.Fprintf(b, "- Lane %s assumes: %s\n", a.Lane, strings.Join(a.Conditions, ", "))
		}
		for _, d := range t.Findings {
			fmt.Fprintf(b, "- Step %s: %s\n", d.Node, d.Text())
			if d.Statement != "" {
				fmt.Fprintf(b, "  - %s: %s\n", d.Names[0], d.Statement)
			}
		}
		b.WriteString("\n")
	}
}

func writeInvariant(b *strings.Builder, l InvariantLine, plan bool) {
	fmt.Fprintf(b, "- %s: %s", l.Ref, l.Statement)
	var notes []string
	if plan {
		notes = append(notes, "of "+l.Of)
	}
	if len(l.GuardedBy) > 0 {
		notes = append(notes, strings.Join(l.GuardedBy, ", ")+" guards it")
	}
	if len(l.RemovedGuards) > 0 {
		notes = append(notes, "guarded by "+strings.Join(l.RemovedGuards, ", ")+", which the plan removes")
	}
	for _, p := range l.Changed {
		notes = append(notes, fmt.Sprintf("%q would change it to: %s", p.Title, p.Text))
	}
	for _, p := range l.Retired {
		notes = append(notes, fmt.Sprintf("%q would retire it", p.Title))
	}
	if l.Pending != nil {
		notes = append(notes, l.Pending.Text())
	}
	if l.ChangedBy != "" {
		notes = append(notes, "as "+l.ChangedBy+" changes it")
	}
	if l.Kind != "" {
		if plan {
			notes = append(notes, l.Kind+" for "+l.For)
		} else {
			notes = append(notes, "the document changes it, in a block for "+l.For)
		}
	}
	if len(notes) > 0 {
		fmt.Fprintf(b, " (%s)", strings.Join(notes, "; "))
	}
	b.WriteString("\n")
	if l.Why != "" {
		fmt.Fprintf(b, "  - why %s\n", l.Why)
	}
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
