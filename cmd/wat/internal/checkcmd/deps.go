package checkcmd

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// Checks are the enabled checks of every module, in run order. Nil holds
	// none.
	Checks []checksapi.Check
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// Stderr receives usage errors and the errors checks return.
	Stderr io.Writer
}
