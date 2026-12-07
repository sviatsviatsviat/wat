package main

import (
	"fmt"
	"go/token"
)

// finding is one report of the analyzer.
type finding struct {
	pos     token.Position
	message string
	// edits are the fix of the finding, applied together or not at all. It is
	// empty when there is none.
	edits []edit
}

// String returns the finding as file:line:column: message.
func (f finding) String() string { return fmt.Sprintf("%s: %s", f.pos, f.message) }
