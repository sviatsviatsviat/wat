package runner

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Call is one wat hook call, which the Runner of its agent runs.
type Call struct {
	// Hooks are the native hooks of the runner's agent, in invocation order. Nil
	// holds none.
	Hooks []hooks.Hook
	// Event is the native event the agent reported.
	Event string
	// Stdin carries the agent's event payload.
	Stdin io.Reader
	// Stdout receives the response to the agent.
	Stdout io.Writer
	// Stderr receives diagnostics.
	Stderr io.Writer
}
