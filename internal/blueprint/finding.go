package blueprint

import (
	"fmt"
	"slices"
	"strings"
)

// Text is the divergence in one line, as the app says it: its class, what it
// is about, and a sentence in the keywords of the block (specification.md
// 11.1). testdata/language/findings.json holds both to the same words.
func (d Divergence) Text() string {
	says, about := d.words()
	if about != "" {
		about = " " + about
	}
	if says != "" {
		says = ": " + says
	}
	return d.Class + about + says
}

func (d Divergence) words() (says, about string) {
	names := strings.Join(d.Names, ", ")
	switch d.Class {
	case DivImplementationOnly:
		return "realizes no step above", ""
	case DivUnrealized:
		return "no step below realizes it", ""
	case DivMerged:
		return "realizes " + andList(d.Nodes), ""
	case DivExpanded:
		return "realized by " + andList(d.Nodes), ""
	case DivScattered:
		if n := len(d.Nodes); n > 1 {
			word := "between"
			if n > 3 {
				word = "among"
			}
			return fmt.Sprintf("%s runs %s %s", d.Nodes[n-1], word, andList(d.Nodes[:n-1])), ""
		}
	case DivReordered:
		if len(d.Nodes) > 0 {
			return fmt.Sprintf("before %s here, after it in %s", d.Nodes[0], d.Lane), ""
		}
	case DivSkipped:
		return "no step in " + d.Lane + " between", ""
	case DivUnestablished:
		return "not true on every route", names
	case DivDropped:
		them := "it"
		if len(d.Names) > 1 {
			them = "them"
		}
		return fmt.Sprintf("no step in %s ensures %s", d.Lane, them), names
	case DivUnguardedChange:
		if len(d.Names) > 0 {
			var terms []string
			for _, t := range d.Names[1:] {
				t = t[strings.Index(t, "#")+1:]
				if !slices.Contains(terms, t) {
					terms = append(terms, t)
				}
			}
			return "add guards " + d.Names[0] + "?", strings.Join(terms, ", ")
		}
	case DivPartlyReached:
		return "some routes end without it", names
	}
	return d.Detail, ""
}

func andList(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}
