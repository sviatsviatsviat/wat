package checkcmd

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// Checks are the enabled checks of every module, in run order. Nil holds
	// none.
	Checks []checks.Check
	// ReadFile reads the file that --commit-message names.
	ReadFile func(string) ([]byte, error)
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// SetResult receives exit code 1 when the checks completed with findings.
	SetResult cli.SetResult
}
