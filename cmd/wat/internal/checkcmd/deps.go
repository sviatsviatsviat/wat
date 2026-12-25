package checkcmd

import (
	"context"
	"errors"
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

// ErrInvalidRules reports that the base holds a configuration that this wat
// cannot use.
var ErrInvalidRules = errors.New("the configuration of the base is not valid")

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// ConfigPath is the configuration file, relative to Root.
	ConfigPath string
	// Checks are the enabled checks of every module, in run order. Nil holds
	// none.
	Checks []checks.Check
	// DefaultBase is the base of the branch when --base gives none.
	DefaultBase string
	// BaseChecks returns Checks as the configuration that base holds enables and
	// sets them. The error wraps ErrInvalidRules when that is not valid.
	BaseChecks func(ctx context.Context, base string) ([]checks.Check, error)
	// Getenv reads the environment, which tells GitHub Actions.
	Getenv func(string) string
	// Stdout receives findings and warnings, one per line.
	Stdout io.Writer
	// SetResult receives exit code 1 when the checks completed with findings.
	SetResult cli.SetResult
}
