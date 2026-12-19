package runner

import (
	"context"
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Call is one wat hook call, which the Runner of its agent runs.
type Call struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WorkTree returns the top level of the work tree that holds dir when it
	// belongs to the repository of Root, else "". Hooks run there, not at Root.
	// Nil keeps Root.
	WorkTree func(ctx context.Context, dir string) (string, error)
	// Hooks are the native hooks of the runner's agent, in invocation order. Nil
	// holds none.
	Hooks []hooks.Hook
	// Event is the native event the agent reported.
	Event string
	// FailClosed makes a failure exit with the agent's deny code instead of 1.
	FailClosed bool
	// Stdin carries the agent's event payload.
	Stdin io.Reader
	// Stdout receives the response to the agent.
	Stdout io.Writer
	// Stderr receives diagnostics.
	Stderr io.Writer
}
