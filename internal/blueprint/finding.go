package blueprint

import (
	"fmt"
	"slices"
	"strings"
)

// Class is a class of divergence: its name, and what it says in a sentence
// (docs/trace.md, 5). testdata/language/words.json holds the program and the
// app to the same words.
type Class struct {
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
}

// Classes are the classes of divergence, in the order of docs/trace.md.
var Classes = []Class{
	{DivImplementationOnly, "A step below the first lane that `realizes` no step."},
	{DivUnrealized, "A step above the last lane that no step `realizes`."},
	{DivMerged, "One step `realizes` several steps of one lane."},
	{DivExpanded, "One step is realized by several steps of one lane."},
	{DivScattered, "Another step runs between the steps that realize this one."},
	{DivReordered, "Two steps come in one order here, and the steps that realize them in the other."},
	{DivSkipped, "A step `realizes` this one past a lane between them."},
	{DivUnestablished, "A step `requires` a condition that is not true on every route to it."},
	{DivDropped, "A step `ensures` a condition that no step below that `realizes` it `ensures`."},
	{DivUnguardedChange, "A step `changes` a term that an invariant mentions, and does not name it in `guards`."},
	{DivPartlyReached, "A route ends without passing a step that `realizes` a goal. A question, not a fault."},
	{DivAssumed, "A step `requires` a condition that no step of its lane `ensures`, and a start does not say so. A question, not a fault."},
	{DivUnresolved, "The `ref` of the step is missing or could not be opened."},
	{DivStale, "What the `ref` points at changed since the plan was written."},
}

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

// OfContracts reports whether the class is one of docs/trace.md 5.5.
func (d Divergence) OfContracts() bool {
	return slices.Contains([]string{DivUnestablished, DivDropped, DivUnguardedChange, DivPartlyReached, DivAssumed}, d.Class)
}

// Quiet reports whether the divergence is no finding: a lane with more
// detail is what it is for. It is in the records and listed only on request.
func (d Divergence) Quiet() bool { return d.Class == DivExpanded }

// Question reports whether the divergence asks and finds no fault.
func (d Divergence) Question() bool { return d.Class == DivPartlyReached || d.Class == DivAssumed }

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
		return "not true " + on(d.Route) + " " + RouteText(d.Route), names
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
		return RouteText(d.Route) + " ends without a goal", ""
	case DivAssumed:
		return "no step of lane " + d.Lane + " makes it true", names
	}
	return d.Detail, ""
}

// on is the word before a route: a route of one step is a place.
func on(route []RouteStep) string {
	if len(route) == 1 {
		return "at"
	}
	return "on"
}

func andList(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}
