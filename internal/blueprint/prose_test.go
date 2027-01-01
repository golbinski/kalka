package blueprint

import (
	"strings"
	"testing"
)

// What a document says outside its typed blocks, as an agent gets it.
//
// kalka: kalka.language#prose-is-not-cut
func TestProse(t *testing.T) {
	f := func(s string) string { return strings.ReplaceAll(s, "~~~", "```") }
	for name, x := range map[string]struct{ in, want string }{
		"all of it": {`---
kalka_domain: lib
---

# The library

Members borrow copies, see [the law](https://example.org/law_(old) "Title") and [the desk](desk.md#open).

## Words

~~~glossary
term copy: One book
~~~

## Times

| Day | Open |
|---|---|
| Monday | [9 to 5](https://example.org/a|b) |

### A file

- one
- two

~~~sh
# not a heading
# The library
~~~

## Rules

~~~invariants
invariant L1: One loan at a time
~~~

Two more words.

## Review log

### comment · a@example.org · 2026-01-01T00:00:00Z · § · rev:00000000 · id:0000

Not prose.
`, `Members borrow copies, see the law and [the desk](desk.md#open).

#### Times

| Day | Open |
|---|---|
| Monday | 9 to 5 |

##### A file

- one
- two

~~~sh
# not a heading
# The library
~~~

#### Rules

Two more words.`},
		"links": {"# T\n\n[**b** `c]`](http://x.org) [![a [x]](https://x.org/i.png)](https://x.org) <https://x.org/y> <a@x.org> https://x.org/z [r][l] [l] [l][] [m](mailto:a@x.org)\n\n[l]: https://x.org/r\n  'And a title'\n[n]: near.md\n\n[n] [](https://x.org/empty)end ![p](https://x.org/p) ![q](q.png) \\[no](https://x.org/no)",
			"**b** `c]` a [x] https://x.org/y <a@x.org> https://x.org/z r l l [m](mailto:a@x.org)\n\n[n]: near.md\n\n[n] end p ![q](q.png) \\[no](https://x.org/no)"},
		"underlined":        {"Title\n=====\n\nFirst\npart\n---\n\ntext\n\n> Quoted\n> ---\n> ## Deep\n> text\n", "#### First part\n\ntext\n\n> #### Quoted\n> #### Deep\n> text"},
		"levels":            {"# T\n\n# Second\n\na\n\n#### Deep\n\nb\n\n###### Deepest ######\n\nc\n", "#### Second\n\na\n\n###### Deep\n\nb\n\n###### Deepest ######\n\nc"},
		"empty":             {"# T\n\n## A\n\n### B\n\n~~~goals\ngoal G1: x\n~~~\n\n## C\n\n### D\n\nd\n\n## E\n", "#### C\n\n##### D\n\nd"},
		"no title":          {"## A\n\na\n", "#### A\n\na"},
		"nothing":           {"# T\n\n~~~glossary\nterm a: b\n~~~\n", ""},
		"in a list":         {"# T\n\n- one\n\n  ~~~invariants\n  invariant L1: x\n  ~~~\n\n- two\n", "- one\n\n- two"},
		"never closed":      {"# T\n\na\n\n~~~invariants\ninvariant L1: x\n", "a"},
		"no line in it":     {"# T\n\na\n\n~~~invariants\n~~~\n\nb\n", "a\n\nb"},
		"a newer format":    {"---\nkalka_format: 99\n---\n# T\n\n~~~invariants\nnew L1\n~~~\n", "~~~invariants\nnew L1\n~~~"},
		"code comes first":  {"# T\n\n    code\n\na\n", "    code\n\na"},
		"after the log":     {"# T\n\na\n\n## Review log\n\n## After\n\nb [x](https://x.org)\n", "a\n\n#### After\n\nb x"},
		"windows line ends": {"# T\r\n\r\n## A\r\n\r\na [x](https://x.org)\r\nb\r\n", "#### A\n\na x\nb"},
	} {
		t.Run(name, func(t *testing.T) {
			d, err := Parse([]byte(f(x.in)))
			if err != nil {
				t.Fatal(err)
			}
			if got := d.Prose(4); got.Text != f(x.want) {
				t.Errorf("got\n%s\nwant\n%s", got.Text, f(x.want))
			}
		})
	}
	d, _ := Parse([]byte("# T\n\n## Two words\n\n| a | b |\n|---|---|\n\n- c — d\n"))
	if p := d.Prose(4); p.Words != 6 || len(p.Headings) != 1 || p.Headings[0] != "Two words" {
		t.Errorf("%+v", p)
	}
}

func FuzzProse(f *testing.F) {
	for _, s := range []string{"# T\n\n[a](http://b \"c\")\n\n> # x\n> ===\n\n```goals\n", "[a]: http://x\n[a]\n===\n", "- # a\n  ```trace\n", "![[a]](//b)", "<http://a>\n\n#\n##\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		d, err := Parse([]byte(s))
		if err != nil {
			return
		}
		p := d.Prose(4)
		NewMatcher([]Term{{Term: "a"}}).MatchProse(p.Text, func(string, string, int) {})
	})
}
