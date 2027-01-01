package check

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
)

// ProseLimit is the most words of prose a context prints, of all domains
// together. A domain that does not fit any more is named, never cut.
const ProseLimit = 4000

// proseNote says what the prose of a domain is, the same text every time.
const proseNote = "It explains, with tables and examples. Where it does not fit an invariant, the invariant counts."

// ContextProse is the prose of one domain on the paths (spec 6.18).
type ContextProse struct {
	// Name is the domain's, as a reference writes it.
	Name    string `json:"name"`
	Version int64  `json:"version,omitempty"`
	Title   string `json:"title"`
	Words   int    `json:"words"`
	// Text is the prose, and Headings are its headings when it is not
	// printed.
	Text     string   `json:"text,omitempty"`
	Headings []string `json:"headings,omitempty"`
}

// ParentProse is the plan above, whose own prose is not in the context.
type ParentProse struct {
	Title string `json:"title"`
	Path  string `json:"path,omitempty"`
	Words int    `json:"words"`
}

// proseNode is a domain on the paths with the name a reference gives it.
type proseNode struct {
	label, key string
	doc        *bp.Document
}

// proseNodes are the domains whose prose the focus gets, at the version they
// are read at: those the plan names, in that order, then the ones above
// them, from the nearest to the root. Each stands once, and a domain after
// every one below it.
func (x *ctx) proseNodes() []proseNode {
	d := x.lens.Domains
	var out []proseNode
	place := func(k, label string) {
		if !slices.ContainsFunc(out, func(n proseNode) bool { return n.key == k }) {
			out = append(out, proseNode{label, k, d.nodes[k]})
		}
	}
	type above struct {
		proseNode
		up int // the most steps down to a named one
	}
	var rest []above
	for _, p := range d.Paths {
		for i, n := range slices.Backward(p.Nodes) {
			if n == x.doc {
				continue // the focus itself
			}
			k, label, up := key(p.Refs[i].Team, n.DomainName()), d.label(p.Refs[i].Team, n.DomainName()), len(p.Nodes)-1-i
			if up == 0 {
				place(k, label)
			} else if j := slices.IndexFunc(rest, func(a above) bool { return a.key == k }); j >= 0 {
				rest[j].up = max(rest[j].up, up)
			} else {
				rest = append(rest, above{proseNode{key: k, label: label}, up})
			}
		}
	}
	slices.SortStableFunc(rest, func(a, b above) int { return cmp.Compare(a.up, b.up) })
	for _, a := range rest {
		place(a.key, a.label)
	}
	return out
}

func (n proseNode) prose(top int) (ContextProse, bp.Prose) {
	p := n.doc.Prose(top)
	return ContextProse{Name: n.label, Version: n.doc.DomainVersion(), Title: n.doc.Title(), Words: p.Words}, p
}

// prose fills the prose of the domains, whole ones while they fit, and says
// where that of the plan above is.
func (x *ctx) prose() {
	left := ProseLimit
	for _, n := range x.proseNodes() {
		x.c.domains++
		c, p := n.prose(4)
		if p.Text == "" {
			continue
		}
		if x.full || p.Words <= left {
			c.Text = p.Text
			left -= p.Words
		} else {
			c.Headings = append([]string{}, p.Headings...)
		}
		x.c.Prose = append(x.c.Prose, c)
	}
	if parent := x.parent(); parent != nil {
		if p := parent.Prose(4); p.Words > 0 {
			x.c.Gaps.ParentProse = &ParentProse{Title: parent.Title(), Words: p.Words}
			if f, ok := x.o.Docs.(Filer); ok {
				x.c.Gaps.ParentProse.Path = f.File(parent)
			}
		}
	}
}

// ProseContext is the prose of one domain on doc's paths, named as a
// reference names it, whatever its size (--prose).
func ProseContext(doc *bp.Document, o Options, name string) (ContextProse, error) {
	x := &ctx{doc: doc, o: o, lens: LensOf(doc, o)}
	nodes := x.proseNodes()
	if len(nodes) == 0 {
		return ContextProse{}, fmt.Errorf("no domain path of the document is here, so there is no prose of %s to print", name)
	}
	var hits, all []string
	var hit proseNode
	for _, n := range nodes {
		all = append(all, n.label)
		if n.label == name || n.key == name || n.doc.DomainName() == name {
			hit, hits = n, append(hits, n.label)
		}
	}
	switch len(hits) {
	case 0:
		return ContextProse{}, fmt.Errorf("%s is not on the domain paths of the document; the domains there are %s", name, strings.Join(all, ", "))
	case 1:
	default:
		return ContextProse{}, fmt.Errorf("%s is a domain of more than one team; ask for %s", name, strings.Join(hits, " or "))
	}
	c, p := hit.prose(2)
	c.Text = p.Text
	return c, nil
}

// ProseMarkdown is one domain's prose as `kalka context --prose` prints it.
func ProseMarkdown(c ContextProse) string {
	s := fmt.Sprintf("# Prose of %s: %s\n\n", c.Name, c.Title)
	if c.Text == "" {
		return s + "It has none: its document holds only typed blocks.\n"
	}
	return s + proseNote + "\n\n" + c.Text + "\n"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return thousands(n) + " " + many
}

// thousands writes 1,685 for 1685.
func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// writeProseGaps says how much prose follows, and what of it does not.
func (c AgentContext) writeProseGaps(b *strings.Builder) {
	printed, words := 0, 0
	var not []string
	for _, p := range c.Prose {
		if p.Text != "" {
			printed, words = printed+1, words+p.Words
		} else {
			not = append(not, fmt.Sprintf("%s (%s)", p.Name, plural(p.Words, "word", "words")))
		}
	}
	switch {
	case c.domains == 0:
	case len(c.Prose) == 0:
		b.WriteString("- Prose of the domains: they have none.\n")
	default:
		b.WriteString("- ")
		if printed > 0 {
			fmt.Fprintf(b, "Prose of %s at the end, %s", plural(printed, "domain", "domains"), plural(words, "word", "words"))
		} else {
			b.WriteString("Prose of the domains")
		}
		if len(not) > 0 {
			fmt.Fprintf(b, "; not printed: %s", strings.Join(not, ", "))
		}
		b.WriteString(".\n")
	}
	if p := c.Gaps.ParentProse; p != nil {
		where := ""
		if p.Path != "" {
			where = p.Path + ", "
		}
		fmt.Fprintf(b, "- The parent plan's own prose is not here: %q, %s%s.\n", p.Title, where, plural(p.Words, "word", "words"))
	}
}

func (c AgentContext) writeProse(b *strings.Builder) {
	if len(c.Prose) == 0 {
		return
	}
	if !strings.HasSuffix(b.String(), "\n\n") {
		b.WriteString("\n")
	}
	b.WriteString("## Prose of the domains\n\n" + proseNote + "\n")
	for _, p := range c.Prose {
		fmt.Fprintf(b, "\n### %s: %s\n\n", p.Name, p.Title)
		if p.Text != "" {
			b.WriteString(p.Text + "\n")
			continue
		}
		under := ""
		if len(p.Headings) > 0 {
			under = ": " + strings.Join(p.Headings, ", ")
		}
		fmt.Fprintf(b, "Not printed, %s%s. Read it with `kalka context %s --prose %s`.\n", plural(p.Words, "word", "words"), under, c.Document, p.Name)
	}
}
