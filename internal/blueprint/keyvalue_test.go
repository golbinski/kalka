package blueprint

import "testing"

// keyValue reads a line as the expression for frontmatter keys does.
func TestKeyValueReadsAsTheExpression(t *testing.T) {
	const key = "repo"
	for _, line := range []string{
		"", "repo", "repo:", "repo: ", "repo:\t", "repo: a", "repo:a", "repo:  a b  ", "repo\t : a", "repo : a: b", "repos: a", "rep: a",
		" repo: a", "repo-x: a", "repo: \"a\" ", "repo:: a", "repo: :", "repo x: a", "repo: a\x0bb", "repo: \xff", "Repo: a", "repo: a\t",
	} {
		want, ok := "", false
		if m := fmKeyRe.FindStringSubmatch(line); m != nil && m[1] == key {
			want, ok = m[2], true
		}
		if got, is := keyValue(line, key); got != want && ok || is != ok {
			t.Errorf("%q: %q %v, the expression says %q %v", line, got, is, want, ok)
		}
	}
}
