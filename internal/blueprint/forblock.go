package blueprint

import (
	"strings"

	"github.com/golbinski/kalka/internal/rules"
)

// `for` and `retires` (docs/language.md): what a blueprint does to the
// domain. A block with `for <node>` is meant for that domain node: an
// item with a name the node has changes that item, any other is new
// there, and `retires <name>` removes one, an invariant by its id or a
// term by its name. Items in a block without `for` are plan-local and
// end with the plan.

// Retire is one `retires` line: the domain item a plan removes.
type Retire struct {
	Ref  string `json:"ref"`
	For  string `json:"for"`
	Line int    `json:"line"`
	// Block is the block it is written in: glossary or invariants.
	Block string `json:"block"`
}

// Retires are the document's retires lines, in order.
func (d *Document) Retires() []Retire { return d.retires }

// ForNodes are the domain nodes the document's for blocks name, each
// once, with the line of the first.
func (d *Document) ForNodes() []Retire {
	var out []Retire
	seen := map[string]bool{}
	for _, f := range d.fors {
		if !seen[f.Ref] {
			seen[f.Ref] = true
			out = append(out, f)
		}
	}
	return out
}

// forDecls takes a block's for and retires lines out of items: the node
// the block is for, and the rest. A domain document has neither (warn
// with code); for is written once, before the block's items (for-misplaced).
func (d *Document) forDecls(p *langParser, items []langItem, block, code string) (string, []langItem) {
	forNode := ""
	var rest []langItem
	seenItem := false
	for _, it := range items {
		switch it.Keyword {
		case "for", "retires":
			if d.IsDomain() {
				p.warn(code, "", it.Line, "%s is for blueprints, which say what they do to a domain; a domain document says what holds now, so it is ignored", it.Keyword)
				continue
			}
			if it.Keyword == "retires" {
				if forNode == "" {
					p.fail(rules.RetiresWithoutFor, "", it.Line, "retires %s removes an item of a domain node; write it in a block that starts with for <domain node>", it.Text)
					continue
				}
				if strings.Contains(it.Text, "#") {
					p.fail(rules.NameInvalid, "", it.Line, "%q is written as a reference; an item is named plainly%s", it.Text, p.plainly("retires", it.Text))
					continue
				}
				if block == InvariantsInfo && !langIDRe.MatchString(it.Text) {
					p.fail(rules.NameInvalid, "", it.Line, "retires names an invariant of the node by its id, such as retires L5, not %q", it.Text)
					continue
				}
				d.retires = append(d.retires, Retire{Ref: it.Text, For: forNode, Line: it.Line, Block: block})
				continue
			}
			if _, _, ok := ParseNode(it.Text); !ok {
				p.fail(rules.ReferenceWithSpaces, "", it.Line, "for names a domain node, such as library.loans or platform/library.loans, not %q", it.Text)
				continue
			}
			if forNode != "" || seenItem {
				p.fail(rules.ForMisplaced, "", it.Line, "a block is for one domain node: write for once, as the block's first line, and start another block for another node")
				continue
			}
			forNode = it.Text
			d.fors = append(d.fors, Retire{Ref: it.Text, For: it.Text, Line: it.Line, Block: block})
		default:
			seenItem = true
			rest = append(rest, it)
		}
	}
	return forNode, rest
}
