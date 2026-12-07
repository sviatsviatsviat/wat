package classfile

import (
	"go/token"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
)

// Finding is one violation of the class-file rule.
type Finding struct {
	// Pos is the name of the offending type or method.
	Pos token.Pos
	// Message is the diagnostic text, which ends without a period.
	Message string
	// Moves are the declarations that, relocated, resolve the finding. The
	// moves of two findings can overlap: they name the same declaration and
	// the same target then.
	Moves []mover.Move
}
