package site

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/golbinski/kalka/internal/github"
)

func TestWrite(t *testing.T) {
	w, err := Write(os.DirFS("../.."), "v9.8.7", "9.8.7", "kalka checks plans\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Pages) != len(Pages()) || len(w.Menu) != 3 || len(w.Examples) < 5 {
		t.Errorf("%d pages, %d sections, %d examples", len(w.Pages), len(w.Menu), len(w.Examples))
	}
	for name, text := range w.Pages {
		if !strings.HasPrefix(text, "---\ntitle: \"") || !strings.Contains(text, "\ndescription: \"") || strings.HasPrefix(strings.TrimSpace(strings.SplitN(text, "\n---\n", 2)[1]), "# ") || strings.Contains(text, "\x00") {
			t.Errorf("%s starts with\n%.300s", name, text)
		}
		if strings.HasPrefix(name, "reference/") && strings.Contains(text, "<kalka-example") {
			t.Errorf("%s has a live example", name)
		}
	}
	has := func(page, text string) {
		t.Helper()
		if !strings.Contains(w.Pages[page], text) {
			t.Errorf("%s does not have %q", page, text)
		}
	}
	has("guide/ci.md", "v=9.8.7\n")
	has("index.md", "](/kalka/start/first-plan/)")
	has("index.md", "\neditUrl: "+Repo+"/edit/main/docs/start/what-kalka-finds.md\n")
	has("reference/commands.md", "kalka checks plans")
	has("reference/documents.md", "]("+Repo+"/blob/v9.8.7/")
}

func TestWriteRefuses(t *testing.T) {
	root := os.DirFS("../..")
	for _, c := range []struct{ line, want string }{
		{"[here](nowhere.md)", "nowhere.md leads nowhere"},
		{"`[here](nowhere.md)` and [out](https://example.org)", ""},
	} {
		_, err := links(c.line, Page{File: "docs/start/first-plan.md"}, "main", root, nil)
		if got := ""; err != nil {
			got = err.Error()
			if got != c.want {
				t.Errorf("%s: %s", c.line, got)
			}
		} else if c.want != "" {
			t.Errorf("%s: no error", c.line)
		}
	}
}

func TestStyles(t *testing.T) {
	raw, err := os.ReadFile("../../web/src/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	colours, inside, err := Styles(strings.ReplaceAll(string(raw), "\r\n", "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(colours, "--accent:") != 2 || strings.Contains(inside, ":root") || !strings.Contains(inside, ".tinline") {
		t.Errorf("%s", colours)
	}
}

func TestFollow(t *testing.T) {
	page := func(s string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(strings.Repeat(`<a href="/kalka/b/">b</a>`, 100) + s)}
	}
	bad, err := Follow(fstest.MapFS{
		"index.html":   page(`<h2 id="here"></h2><a class="x" href="#here">1</a><a href="#gone">2</a><a href="/kalka/b/#there">3</a><a href="/b/">4</a><a href="/kalka/c/">5</a><a href="https://example.org/x">6</a>`),
		"b/index.html": page(`<h2 id="there"></h2><template><a href="#in-the-drawing">7</a></template>`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "index.html: #gone: index.html has no #gone\nindex.html: /b/: b/index.html is not below /kalka/\nindex.html: /kalka/c/: there is no c/index.html"; strings.Join(bad, "\n") != strings.Replace(want, "/b/: b/index.html is", "/b/ is", 1) {
		t.Errorf("%s", strings.Join(bad, "\n"))
	}
}

// The page's old address is there for links given out before, not for ours,
// and kalka open knows both.
//
// kalka: kalka.projects#links-stay
func TestOldAddress(t *testing.T) {
	if github.Site != Address {
		t.Errorf("kalka open knows links below %s, the site is at %s", github.Site, Address)
	}
	pages := fstest.MapFS{"github/index.html": {}, "view/index.html": {Data: []byte(`<a href="/kalka/github/">moved</a>`)}}
	pages["index.html"] = &fstest.MapFile{Data: []byte(strings.Repeat(`<a href="/kalka/github/?repo=a/b#/doc/c.md">b</a>`, 100) + `<a href="` + Address + `view/?repo=a/b&amp;path=c#/doc/d.md">old</a>`)}
	bad, err := Follow(pages)
	if want := "index.html: " + Address + "view/?repo=a/b&path=c#/doc/d.md: the page is at /kalka/github/ now"; err != nil || strings.Join(bad, "\n") != want {
		t.Errorf("%v %s", err, strings.Join(bad, "\n"))
	}
}

// The page about walkthroughs shows them: with what the stops name and find.
func TestExampleWalkthroughs(t *testing.T) {
	w, err := Write(os.DirFS("../.."), "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range w.Examples {
		if len(e.Walkthroughs) == 0 {
			continue
		}
		last := e.Walkthroughs[len(e.Walkthroughs)-1].Stops
		if s := last[len(last)-1]; len(e.Walkthroughs) != 2 || len(s.Without) != 1 || len(s.Finds) == 0 || s.Finds[0].About == "" {
			t.Errorf("%s: %+v", e.Name, e.Walkthroughs)
		}
		return
	}
	t.Error("no example has a walkthrough")
}
