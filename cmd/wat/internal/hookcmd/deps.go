package hookcmd

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Runners run the hooks of one agent each; --agent selects one.
	Runners []common.Runner
	// Root is the absolute path of the directory wat runs in.
	Root string
	// Hooks are the enabled hooks in invocation order. Nil holds none.
	Hooks []common.Hook
	// Stdin carries the agent's event payload.
	Stdin io.Reader
	// Stdout receives the response to the agent.
	Stdout io.Writer
	// Stderr receives diagnostics.
	Stderr io.Writer
}
