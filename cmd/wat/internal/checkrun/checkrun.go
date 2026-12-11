package checkrun

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Root is the absolute path of the directory containing .wat.json.
	Root string
	// Checks are in run order: those of every module, enabled or not, so that
	// selectors can tell a disabled check from a missing one. Nil holds none.
	Checks []checksapi.Check
	// ProjectErr is why the project or its configuration could not be loaded.
	// Run reports it before using Root or Checks.
	ProjectErr error
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// Stderr receives usage and configuration errors and the errors checks
	// return.
	Stderr io.Writer
}
