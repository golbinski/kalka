package blueprint

import (
	"bytes"
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Prose is a document's text outside its typed blocks, as a context for an
// agent prints it (spec 6.18).
type Prose struct {
	// Text is Markdown with LF endings, without an end of line at its end.
	Text string
	// Headings are the texts of its headings, in order.
	Headings []string
	// Words counts what has a letter or a digit in it.
	Words int
}

// edit replaces a part of a text.
type edit struct {
	from, to int
	with     string
}

// Prose is the body as it is written, with its tables, lists and code.
// Left out are the title, the typed blocks, the review log, and a heading
// with nothing left under it. The highest heading gets the level top, those
// below it follow, and what is inside a code block stays as it is. A link to
// the web is its text alone.
func (d *Document) Prose(top int) Prose {
	var parts []string
	typed := true
	if v := d.get(KeyFormat); v != "" && v != FormatVersion {
		typed = false // they are code to this kalka, and nothing of them was read
	}
	title := true
	for _, lines := range [][]string{d.pre, d.tail} {
		if s := proseOf(lines, typed, &title); s != "" {
			parts = append(parts, s)
		}
	}
	s := shiftHeadings(strings.Join(parts, "\n\n"), top)
	p := Prose{Text: s, Words: countWords(s)}
	_ = ast.Walk(parseMarkdown(s), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			p.Headings = append(p.Headings, strings.TrimSpace(inlineText(h, []byte(s))))
		}
		return ast.WalkContinue, nil
	})
	return p
}

// MatchProse finds the terms of m in a Markdown text, outside its code.
func (m *Matcher) MatchProse(s string, hit func(surface, qualifier string, term int)) {
	for _, r := range collectRuns(parseMarkdown(s), &textSource{lf: s}, func(int) bool { return true }) {
		for _, x := range m.Match(r.text) {
			hit(r.text[x.Start:x.End], Qualifier(r.text, x.Start), x.Term)
		}
	}
}

func parseMarkdown(s string) ast.Node {
	return goldmark.DefaultParser().Parse(text.NewReader([]byte(s)))
}

func countWords(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.ContainsFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return n
}

// proseOf is a part of the body without its typed blocks, its title while
// title is true, its links to the web and the headings left with nothing.
func proseOf(lines []string, typed bool, title *bool) string {
	s, _ := lfText(lines)
	src := []byte(s)
	root := parseMarkdown(s)
	var edits []edit
	// drop takes whole lines out, and the blank ones after them.
	drop := func(from, to int) {
		from, to = lineStart(src, from), lineEnd(src, to)
		for to < len(src) {
			end := lineEnd(src, to)
			if len(bytes.TrimSpace(src[to:end])) > 0 {
				break
			}
			to = end
		}
		edits = append(edits, edit{from, to, ""})
	}
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if *title && n.Level == 1 && n.Parent() == root {
				*title = false
				drop(n.Pos(), headingEnd(n, src))
				return ast.WalkSkipChildren, nil
			}
		case *ast.FencedCodeBlock:
			if typed && n.Info != nil && slices.Contains(Kinds, infoWord(string(n.Info.Segment.Value(src)))) {
				drop(n.Info.Segment.Start, fenceEnd(n, src))
			}
			return ast.WalkSkipChildren, nil
		case *ast.LinkReferenceDefinition:
			if ls := n.Lines(); onTheWeb(n.Destination) && ls.Len() > 0 {
				drop(ls.At(0).Start, ls.At(ls.Len()-1).Stop-1)
			}
			return ast.WalkSkipChildren, nil
		case *ast.Link:
			if onTheWeb(n.Destination) {
				edits = append(edits, unlink(n, 1, src)...)
			}
		case *ast.Image:
			if onTheWeb(n.Destination) {
				edits = append(edits, unlink(n, 2, src)...)
			}
		case *ast.AutoLink:
			if u := n.URL(src); onTheWeb(u) && n.Pos() >= 0 && n.Pos() < len(src) && src[n.Pos()] == '<' {
				edits = append(edits, edit{n.Pos(), n.Pos() + len(n.Label(src)) + 2, string(n.Label(src))})
			}
		}
		return ast.WalkContinue, nil
	})
	return dropEmptyHeadings(apply(s, edits))
}

// apply makes the edits. One inside another that takes its lines out is
// gone with them.
func apply(s string, edits []edit) string {
	slices.SortStableFunc(edits, func(a, b edit) int { return a.from - b.from })
	var b strings.Builder
	at := 0
	for _, e := range edits {
		if e.from < at {
			continue
		}
		b.WriteString(s[at:e.from] + e.with)
		at = e.to
	}
	b.WriteString(s[at:])
	return b.String()
}

// dropEmptyHeadings takes out each heading with nothing under it, neither
// text nor a heading that has some.
func dropEmptyHeadings(s string) string {
	src := []byte(s)
	root := parseMarkdown(s)
	var edits []edit
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok {
			continue
		}
		empty := true
		for x := h.NextSibling(); x != nil; x = x.NextSibling() {
			under, heading := x.(*ast.Heading)
			if !heading {
				empty = false
				break
			}
			if under.Level <= h.Level {
				break
			}
		}
		if empty {
			end := lineEnd(src, headingEnd(h, src))
			for end < len(src) && src[end] == '\n' {
				end++
			}
			edits = append(edits, edit{lineStart(src, h.Pos()), end, ""})
		}
	}
	// Spaces that begin the first line say that it is code.
	return strings.Trim(strings.TrimRight(apply(s, edits), " \t\n"), "\n")
}

// shiftHeadings writes each heading with # signs, the highest at level top
// and none deeper than Markdown has.
func shiftHeadings(s string, top int) string {
	src := []byte(s)
	var hs []*ast.Heading
	by := 6
	_ = ast.Walk(parseMarkdown(s), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			hs, by = append(hs, h), min(by, h.Level)
		}
		return ast.WalkContinue, nil
	})
	by = max(top-by, 0)
	var edits []edit
	for _, h := range hs {
		marks := strings.Repeat("#", min(h.Level+by, 6))
		at := h.Pos()
		if src[at] == '#' && !underlined(h, src) {
			edits = append(edits, edit{at, at + h.Level, marks})
			continue
		}
		// Underlined, maybe on several lines: one line with signs.
		ls := h.Lines()
		var words []string
		for i := range ls.Len() {
			seg := ls.At(i)
			words = append(words, strings.TrimSpace(string(seg.Value(src))))
		}
		to := lineEnd(src, headingEnd(h, src))
		if to > 0 && src[to-1] == '\n' {
			to--
		}
		edits = append(edits, edit{ls.At(0).Start, to, marks + " " + strings.Join(words, " ")})
	}
	return apply(s, edits)
}

// underlined reports a heading written with a line of = or - below it.
func underlined(h *ast.Heading, src []byte) bool {
	ls := h.Lines()
	if ls.Len() == 0 {
		return false
	}
	// The text of the other kind begins after its signs.
	return ls.At(0).Start == h.Pos()
}

// headingEnd is an offset on the last line of a heading.
func headingEnd(h *ast.Heading, src []byte) int {
	ls := h.Lines()
	if ls.Len() == 0 || !underlined(h, src) {
		return h.Pos()
	}
	return min(lineEnd(src, ls.At(ls.Len()-1).Start), len(src)-1)
}

// fenceEnd is an offset on the last line of a fenced block: its closing
// line, when it has one.
func fenceEnd(f *ast.FencedCodeBlock, src []byte) int {
	at := f.Info.Segment.Start
	if ls := f.Lines(); ls.Len() > 0 {
		at = ls.At(ls.Len() - 1).Start
	}
	next := lineEnd(src, at)
	if next >= len(src) {
		return at
	}
	l := strings.TrimLeft(string(src[next:lineEnd(src, next)]), " \t>")
	if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
		return next
	}
	return at
}

func lineStart(src []byte, at int) int { return bytes.LastIndexByte(src[:at], '\n') + 1 }

// lineEnd is the offset after the line that at is on.
func lineEnd(src []byte, at int) int {
	if i := bytes.IndexByte(src[at:], '\n'); i >= 0 {
		return at + i + 1
	}
	return len(src)
}

func onTheWeb(dest []byte) bool {
	s := strings.ToLower(string(dest))
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "//")
}

// unlink leaves of a link its text: open is the length of what stands before
// the text, [ or ![.
func unlink(n ast.Node, open int, src []byte) []edit {
	from, end := n.Pos(), textEnd(n, src)
	if from < 0 || end < from+open || end >= len(src) || src[end] != ']' {
		return nil
	}
	return []edit{{from, from + open, ""}, {end, linkEnd(src, end), ""}}
}

// textEnd is the offset of the ] that ends the text of a link or an image.
func textEnd(n ast.Node, src []byte) int {
	at := n.Pos()
	if last := n.LastChild(); last != nil {
		at = nodeEnd(last, src)
	} else if at >= 0 {
		at += bytes.IndexByte(src[at:], '[') + 1
	}
	if at < 0 {
		return -1
	}
	// Between the last text and the ] stand only the marks of emphasis.
	if i := bytes.IndexByte(src[at:], ']'); i >= 0 {
		return at + i
	}
	return -1
}

// nodeEnd is the offset after an inline node, up to marks that hold no ].
func nodeEnd(n ast.Node, src []byte) int {
	switch n := n.(type) {
	case *ast.Text:
		return n.Segment.Stop
	case *ast.RawHTML:
		if k := n.Segments.Len(); k > 0 {
			return n.Segments.At(k - 1).Stop
		}
	case *ast.AutoLink:
		return n.Pos() + len(n.Label(src)) + 1
	case *ast.Link, *ast.Image:
		if end := textEnd(n, src); end >= 0 && end < len(src) {
			return linkEnd(src, end)
		}
	}
	if last := n.LastChild(); last != nil {
		return nodeEnd(last, src)
	}
	return n.Pos()
}

// linkEnd is the offset after a link whose text ends with the ] at end: its
// (address "title"), its [label], or nothing.
func linkEnd(src []byte, end int) int {
	at := end + 1
	if at >= len(src) {
		return at
	}
	until := func(c byte) bool {
		for ; at < len(src); at++ {
			if src[at] == '\\' {
				at++
			} else if src[at] == c {
				at++
				return true
			}
		}
		return false
	}
	switch src[at] {
	case '[':
		if at++; until(']') {
			return at
		}
	case '(':
		at++
		space := func() {
			for at < len(src) && (src[at] == ' ' || src[at] == '\t' || src[at] == '\n') {
				at++
			}
		}
		space()
		if at < len(src) && src[at] == '<' {
			until('>')
		} else {
			for depth := 0; at < len(src); at++ {
				c := src[at]
				if c == '\\' {
					at++
					continue
				}
				if c == ' ' || c == '\t' || c == '\n' || c == ')' && depth == 0 {
					break
				}
				if c == '(' {
					depth++
				} else if c == ')' {
					depth--
				}
			}
		}
		space()
		if at < len(src) && src[at] != ')' {
			q := src[at]
			if q == '(' {
				q = ')'
			}
			at++
			until(q)
			space()
		}
		if at < len(src) && src[at] == ')' {
			return at + 1
		}
	}
	return end + 1
}
