package site

import (
	"os"
	"testing"
)

func TestEveryPageIsListed(t *testing.T) {
	if err := Missing(os.DirFS("../..")); err != nil {
		t.Error(err)
	}
	seen := map[string]bool{}
	for _, p := range Pages() {
		if seen[p.Slug] || p.Label == "" || p.File == "" && p.Slug != CommandsPage {
			t.Errorf("%+v", p)
		}
		seen[p.Slug] = true
	}
	if len(Sections) != 3 {
		t.Errorf("%d sections", len(Sections))
	}
}

func TestBlocks(t *testing.T) {
	bs := Blocks("Put this into `a.md`\nand not `b/c.md`:\n\n````markdown\n# A\n\n```goals\ngoal G1: A\n```\n````\n\n```console\n$ kalka check a.md\none\ntwo\n$ echo $?\n0\n```\n")
	if len(bs) != 2 || bs[0].File != "b/c.md" || !bs[0].Live() || bs[0].Body != "# A\n\n```goals\ngoal G1: A\n```\n" || bs[1].File != "" || bs[1].First != 11 || bs[1].Last != 17 {
		t.Fatalf("%+v", bs)
	}
	cs, err := bs[1].Commands()
	if err != nil || len(cs) != 2 || cs[0] != (Command{"kalka check a.md", "one\ntwo\n"}) || cs[1] != (Command{"echo $?", "0\n"}) {
		t.Fatalf("%v %+v", err, cs)
	}
}

func TestSame(t *testing.T) {
	for _, c := range []struct {
		says, prints string
		want         bool
	}{
		{"a\nb\n", "a\nb\n", true},
		{"a\n", "a\nb\n", false},
		{"b\n", "a\nb\n", false},
		{"", "", true},
		{"", "a\n", false},
		{"a\n…\nd\n", "a\nb\nc\nd\n", true},
		{"a\n…\nc\n", "a\nb\nc\nd\n", false},
		{"a\n…\n", "a\nb\nc\n", true},
		{"…\nc\n", "a\nb\nc\n", true},
		{"a\n…\nb\n…\nd\n", "a\nx\nb\ny\nd\n", true},
		{"a\n…\nbx\n", "a\nx\nb\n", false},
	} {
		if got := Same(c.says, c.prints); got != c.want {
			t.Errorf("Same(%q, %q) = %v", c.says, c.prints, got)
		}
	}
}

func TestPatch(t *testing.T) {
	if got, err := Patch("a\nb\nc\n", " a\n-b\n+x\n+y\n c\n"); err != nil || got != "a\nx\ny\nc\n" {
		t.Errorf("%q %v", got, err)
	}
	for _, d := range []string{" x\n", "a\n", " b\n"} {
		if _, err := Patch("a\nb\n\nb\n", d); err == nil {
			t.Errorf("%q applied", d)
		}
	}
}
