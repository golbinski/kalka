package site

import (
	"fmt"
	"regexp"
	"strings"
)

var pageWide = regexp.MustCompile(`(?m)^\s*(?:html|body|:root)\b[^;]*$`)

// Styles splits the app's style sheet for the live examples: the colours,
// set on the example by the page's theme, and the rest, for a shadow root.
func Styles(app string) (colours, inside string, err error) {
	cut := func(start, end string) (string, error) {
		i := strings.Index(app, start)
		if i < 0 {
			return "", fmt.Errorf("web/src/styles.css has no %q", start)
		}
		j := strings.Index(app[i:], end)
		if j < 0 {
			return "", fmt.Errorf("web/src/styles.css: %q does not end", start)
		}
		block := app[i+len(start) : i+j]
		app = app[:i] + app[i+j+len(end):]
		return block, nil
	}
	dark, err := cut("@media (prefers-color-scheme: dark) {\n  :root {", "\n  }\n}\n")
	if err != nil {
		return "", "", err
	}
	light, err := cut(":root {", "\n}\n")
	if err != nil {
		return "", "", err
	}
	if n := strings.Count(app, "\nhtml,\nbody {"); n != 1 {
		return "", "", fmt.Errorf("web/src/styles.css styles html and body %d times", n)
	}
	app = strings.Replace(app, "\nhtml,\nbody {", "\n:host {", 1)
	if m := pageWide.FindString(app); m != "" {
		return "", "", fmt.Errorf("web/src/styles.css: %q styles the page; a live example has none", strings.TrimSpace(m))
	}
	// The dark colours leave out what is the same in both, such as fonts.
	return "kalka-example {" + light + "\n}\n:root[data-theme='dark'] kalka-example {" + dark + "\n}\n", app, nil
}
