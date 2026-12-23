package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// baseTree writes the Markdown files that the paths, files or folders in
// repositories, held at a commit into a new temporary folder, which the
// caller removes. It reads git objects only: the working tree and the
// index stay as they are (spec 12.4).
func baseTree(commit string, paths []string) (dir string, err error) {
	dir, err = os.MkdirTemp("", "kalka-base-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	written := 0
	for i, p := range paths {
		in, base := p, ""
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			in, base = filepath.Dir(p), filepath.Base(p)
		}
		// git resolves links on the way; the prefix is what it calls in.
		prefix, err := git(in, nil, "rev-parse", "--show-prefix")
		if err != nil {
			return dir, err
		}
		hash, err := git(in, nil, "rev-parse", "--verify", "--quiet", "--end-of-options", commit+"^{commit}")
		if err != nil {
			return dir, fmt.Errorf("%s names no commit of the repository of %s", commit, p)
		}
		tree := []string{"ls-tree", "-r", "-z", "--full-tree", strings.TrimSpace(string(hash))}
		at := strings.TrimSuffix(strings.TrimSuffix(string(prefix), "\n"), "/")
		if base != "" {
			at = strings.TrimPrefix(at+"/"+base, "/")
		}
		if at != "" {
			tree = append(tree, "--", ":(literal)"+at)
		}
		list, err := git(in, nil, tree...)
		if err != nil {
			return dir, err
		}
		var ask bytes.Buffer
		n := 0
		for _, l := range strings.Split(string(list), "\x00") {
			meta, name, ok := strings.Cut(l, "\t")
			f := strings.Fields(meta)
			if !ok || len(f) != 3 || f[1] != "blob" || f[0] == "120000" || !strings.EqualFold(filepath.Ext(name), ".md") || hidden(strings.TrimPrefix(name, at)) {
				continue
			}
			ask.WriteString(f[2] + "\n")
			n++
		}
		if n == 0 {
			continue
		}
		blobs, err := git(in, &ask, "cat-file", "--batch")
		if err != nil {
			return dir, err
		}
		for range n {
			head, rest, ok := bytes.Cut(blobs, []byte("\n"))
			f := strings.Fields(string(head))
			if !ok || len(f) != 3 {
				return dir, fmt.Errorf("git answered %q", head)
			}
			size, err := strconv.Atoi(f[2])
			if err != nil || size < 0 || len(rest) < size+1 {
				return dir, fmt.Errorf("git answered %q", head)
			}
			// The names do not matter: a domain is known by its frontmatter.
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d-%d.md", i, written)), rest[:size], 0o600); err != nil {
				return dir, err
			}
			written++
			blobs = rest[size+1:]
		}
	}
	return dir, nil
}

// hidden reports a path through a dot-directory, which kalka leaves out.
func hidden(path string) bool {
	for _, s := range strings.Split(filepath.ToSlash(filepath.Dir(path)), "/") {
		if len(s) > 1 && s[0] == '.' {
			return true
		}
	}
	return false
}

// git runs one git command in dir and returns its output.
func git(dir string, in *bytes.Buffer, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if in != nil {
		cmd.Stdin = in
	}
	var out, msg bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &msg
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("git is not installed")
		}
		if m := strings.TrimSpace(msg.String()); m != "" {
			return nil, errors.New(m)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out.Bytes(), nil
}
