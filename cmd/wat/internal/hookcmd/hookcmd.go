package hookcmd

import (
	"context"
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dispatch"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// ExitError is the exit code Run returns when the project or its
// configuration could not be loaded, or a hook, decode, merge or encode step
// failed. Claude Code and Cursor treat it as fail-open. Every other code
// comes from the hooks unchanged: 0 and the agent's own block or deny codes.
// With Config.FailClosed the agent's fail-closed code replaces it.
const ExitError = 1

// Config holds the options of Run.
type Config struct {
	// Agent is the canonical agent dialect name ("claude", "copilot" or
	// "cursor"). It must not be empty.
	Agent string
	// Event is the native event name the agent reported, for example
	// "PreToolUse". It must not be empty.
	Event string
	// FailClosed maps every failure to the agent's fail-closed exit code
	// instead of ExitError: 2 for Claude Code and Cursor, which deny on it,
	// and 1 for Copilot, which treats 2 as a warning, so the flag changes
	// nothing there. Codes of a successful dispatch pass through.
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

// Run executes wat hook: it dispatches the native event cfg.Event of cfg.Agent
// to the repository's enabled hooks. With none enabled for the event, it warns
// on stderr and returns 0. A project, configuration or dispatch failure
// returns ExitError, or the agent's fail-closed code with cfg.FailClosed; the
// first two do not read stdin.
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
