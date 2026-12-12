package hookcmd

import (
	"context"
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dispatch"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// ExitError is Run's code for a configuration, hook, decode, merge or encode
// failure, which Claude Code and Cursor treat as fail-open. Config.FailClosed
// replaces it.
const ExitError = 1

// Config holds the options of Run.
type Config struct {
	// Agent is the canonical agent dialect name ("claude", "copilot" or
	// "cursor"). It must not be empty.
	Agent string
	// Event is the native event name the agent reported, for example
	// "PreToolUse". It must not be empty.
	Event string
	// FailClosed makes every failure exit 2 for Claude Code and Cursor, which
	// deny on it, and 1 for Copilot, which only warns on 2.
	FailClosed bool
}

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Root is the absolute path of the directory containing .wat.json.
	Root string
	// Hooks are the enabled hooks in invocation order. Nil holds none.
	Hooks []common.Hook
	// ProjectErr is why the project or its configuration could not be loaded.
	// Run reports it without reading the payload.
	ProjectErr error
	// Stdin carries the agent's event payload.
	Stdin io.Reader
	// Stdout receives the response to the agent.
	Stdout io.Writer
	// Stderr receives diagnostics and any response the agent reads from
	// stderr.
	Stderr io.Writer
}

// Run executes wat hook for cfg.Agent's cfg.Event and returns the exit code: 0
// with a warning when no hook is enabled, ExitError or the fail-closed code on
// failure.
func Run(ctx context.Context, cfg Config, deps Deps) int {
	fail := ExitError
	if cfg.FailClosed {
		fail = dialect.FailClosedExit(cfg.Agent)
	}
	if deps.ProjectErr != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat hook: %v\n", deps.ProjectErr)
		return fail
	}
	code := dispatch.Run(ctx,
		dispatch.Request{Root: deps.Root, Hooks: deps.Hooks, Agent: cfg.Agent, Event: cfg.Event},
		dispatch.Streams{In: deps.Stdin, Out: deps.Stdout, Err: deps.Stderr})
	if code == ExitError {
		return fail
	}
	return code
}
