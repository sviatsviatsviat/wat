package hookcmd

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/cli"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// GetRunner returns the Runner of the agent that --agent names, and whether
	// there is one.
	GetRunner func(agent string) (common.Runner, bool)
	// SetResult receives the runner's exit code.
	SetResult cli.SetResult
	// Root is the absolute path of the directory wat runs in.
	Root string
	// GetHooks returns the enabled hooks of an agent, in invocation order.
	GetHooks func(agent string) []hooks.Hook
	// Stdin carries the agent's event payload.
	Stdin io.Reader
	// Stdout receives the response to the agent.
	Stdout io.Writer
	// Stderr receives diagnostics.
	Stderr io.Writer
}
