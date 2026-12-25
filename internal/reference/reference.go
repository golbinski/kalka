// Package reference embeds BLUEPRINT-REFERENCE.md (spec 6.13): what a
// blueprint useful to agents usually contains. It is guidance written to
// be used unchanged as an agent skill file, never a requirement.
package reference

import (
	_ "embed"
)

// Version names this text of the reference, as `kalka reference
// version` and `kalka version` print it.
const Version = "kalka-blueprint@v4"

// FileName is the name the reference is exported under.
const FileName = "BLUEPRINT-REFERENCE.md"

//go:embed BLUEPRINT-REFERENCE.md
var text string

// Bytes returns the embedded reference.
func Bytes() []byte { return []byte(text) }
