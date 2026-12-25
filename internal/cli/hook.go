package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/check"
)

const (
	hookInput = 64 << 20 // an edit's JSON holds the whole file, at times twice
	hookLines = 20       // diagnostics told at once
)

// hookEdit is what the tools say about an edit: Claude Code tool_input,
// Copilot CLI toolArgs, which may come as an object or as a string.
type hookEdit struct {
	Cwd       string          `json:"cwd"`
	ToolInput json.RawMessage `json:"tool_input"`
	ToolArgs  json.RawMessage `json:"toolArgs"`
}

// cmdCheckHook is `kalka check --hook`, which a tool runs after each edit
// of an agent (docs/agents.md): it tells the agent the errors of a kalka
// file. It must never stop an agent's work, so whatever fails here is
// silent, and the exit code is always 0.
func cmdCheckHook(stdin io.Reader, stdout io.Writer) (code int) {
	defer func() { _ = recover() }()
	if stdin == nil {
		return exitOK
	}
	raw, err := io.ReadAll(io.LimitReader(stdin, hookInput))
	var in hookEdit
	if err != nil || json.Unmarshal(raw, &in) != nil {
		return exitOK
	}
	args, copilot := in.ToolInput, false
	if len(args) == 0 {
		args, copilot = in.ToolArgs, true
	}
	path := editedFile(args)
	if path == "" {
		return exitOK
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(in.Cwd, path)
	}
	says := hookSays(path)
	switch {
	case says == "":
	case copilot:
		writeJSON(stdout, map[string]string{"additionalContext": says})
	default:
		writeJSON(stdout, map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "PostToolUse", "additionalContext": says}})
	}
	return exitOK
}

// editedFile is the path in the arguments of an edit.
func editedFile(args json.RawMessage) string {
	var text string
	if json.Unmarshal(args, &text) == nil {
		args = json.RawMessage(text)
	}
	var v map[string]any
	if json.Unmarshal(args, &v) != nil {
		return ""
	}
	for _, k := range []string{"file_path", "path", "filePath"} {
		if s, ok := v[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// hookSays is what the agent is told about a file: "" when it is not
// kalka's, or has no errors.
func hookSays(path string) string {
	if !slices.Contains([]string{".md", ".markdown"}, strings.ToLower(filepath.Ext(path))) {
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil || !kalkaFile(raw) {
		return ""
	}
	folder := checkFolder("", []string{path})
	var lines []string
	for _, p := range checkPath(path, check.Options{Domains: folder.Tree(), Docs: folder}).Diagnostics {
		if p.Severity == bp.Blocking || p.Severity == bp.Error {
			var b strings.Builder
			printProblem(&b, path, p)
			lines = append(lines, b.String())
		}
	}
	if len(lines) == 0 {
		return ""
	}
	more := ""
	if n := len(lines) - hookLines; n > 0 {
		lines, more = lines[:hookLines], fmt.Sprintf("and %d more: run kalka check\n", n)
	}
	return "kalka check found errors in the file you just edited. Fix them before you go on.\n" + strings.Join(lines, "") + more
}

var (
	kalkaKey   = regexp.MustCompile(`^kalka_[a-z_]+[ \t]*:`)
	kalkaFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \t]*(goals|invariants|glossary|trace)\\b")
	anyFence   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
)

// kalkaFile reports whether a Markdown file has a kalka_ key in its
// frontmatter or a typed block. A block shown inside another fence is an
// example, not a block.
func kalkaFile(raw []byte) bool {
	if !bytes.Contains(raw, []byte("kalka_")) && !kalkaWord(raw) {
		return false
	}
	fence, front := "", false
	for i, l := range strings.Split(string(raw), "\n") {
		l = strings.TrimSuffix(l, "\r")
		switch {
		case i == 0 && strings.TrimPrefix(l, "\ufeff") == "---":
			front = true
		case front:
			if kalkaKey.MatchString(l) {
				return true
			}
			front = l != "---"
		case fence != "":
			if t := strings.TrimSpace(l); strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
		case kalkaFence.MatchString(l):
			return true
		default:
			if m := anyFence.FindStringSubmatch(l); m != nil {
				fence = m[1]
			}
		}
	}
	return false
}

// kalkaWord reports whether a fence could open a typed block: most
// Markdown has none, and is done with here.
func kalkaWord(raw []byte) bool {
	for _, k := range []string{"goals", "invariants", "glossary", "trace"} {
		if bytes.Contains(raw, []byte("`"+k)) || bytes.Contains(raw, []byte("~"+k)) || bytes.Contains(raw, []byte("` "+k)) || bytes.Contains(raw, []byte("~ "+k)) {
			return true
		}
	}
	return false
}
