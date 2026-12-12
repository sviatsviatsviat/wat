package cohesion

import (
	"fmt"
	"go/token"
)

// Finding is one declaration that is not with its unit.
type Finding struct {
	// Pos is the name of the declaration.
	Pos token.Position
	// Message is the diagnostic text, which ends without a period.
	Message string
	// Moves bring the whole unit together. They are nil for a func used only
	// from another package, moved by hand.
	Moves []Move
}

// String renders the finding as file:line:column: message.
func (f Finding) String() string { return fmt.Sprintf("%s: %s", f.Pos.String(), f.Message) }
