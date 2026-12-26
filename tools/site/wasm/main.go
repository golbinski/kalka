//go:build js && wasm

// Command wasm is the checker for the site's live examples: it gives the
// page kalkaCheck(name, text, beside), which answers with the JSON of
// site.Checked. beside is a JSON list of the page's other documents.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/golbinski/kalka/internal/site"
)

const unread = `{"lines":"","says":"not read","traces":[]}`

func main() {
	js.Global().Set("kalkaCheck", js.FuncOf(func(_ js.Value, args []js.Value) (answer any) {
		// A panic would end the program, and with it every later answer.
		defer func() {
			if recover() != nil {
				answer = unread
			}
		}()
		var beside []string
		if err := json.Unmarshal([]byte(args[2].String()), &beside); err != nil {
			beside = nil
		}
		out, err := json.Marshal(site.Check(args[0].String(), args[1].String(), beside))
		if err != nil {
			return unread
		}
		return string(out)
	}))
	select {}
}
