package hookcmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

// Cmd is the wat hook command, whose flags Kong parses into it. New builds one.
type Cmd struct {
	deps       Deps
	Agent      string `help:"agent that reported the event (claude, copilot, cursor); required"`
	Event      string `help:"native event name the agent reported, for example PreToolUse; required"`
	FailClosed bool   `help:"when wat or a hook fails, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1"`
}

// New returns the command that runs hooks of deps.
func New(deps Deps) Cmd {
	return Cmd{deps: deps}
}

// Run runs the hooks. It returns nil or a shared.Status: the agent's code, or 1
// for invalid usage. A failure exits 1, or with FailClosed the agent's deny code.
func (c Cmd) Run() error {
	if err := shared.ValidateDialect(c.Agent); err != nil {
		_, _ = fmt.Fprintf(c.deps.Stderr, "wat hook: %v\n", err)
		return shared.Status(shared.ExitUsage)
	}
	agent := shared.ParseDialect(c.Agent)
	event := strings.TrimSpace(c.Event)
	if agent == "" || event == "" {
		_, _ = fmt.Fprintln(c.deps.Stderr, "wat hook: --agent and --event are required")
		return shared.Status(shared.ExitUsage)
	}
	if code := c.runHooks(context.Background(), agent, event); code != 0 {
		return shared.Status(code)
	}
	return nil
}

func (c Cmd) runHooks(ctx context.Context, agent, event string) int {
	// Claude Code and Cursor treat exit 1 as fail-open.
	fail := exitError
	if c.FailClosed {
		fail = failClosedExit(agent)
	}
	if c.deps.ProjectErr != nil {
		_, _ = fmt.Fprintf(c.deps.Stderr, "wat hook: %v\n", c.deps.ProjectErr)
		return fail
	}
	code := dispatch(ctx,
		request{Root: c.deps.Root, Hooks: c.deps.Hooks, Agent: agent, Event: event},
		streams{In: c.deps.Stdin, Out: c.deps.Stdout, Err: c.deps.Stderr})
	if code == exitError {
		return fail
	}
	return code
}

const help = `Run the hooks of the modules that the repository's .wat.json enables, for
one native event that an agent reports, reading the event payload from stdin.

Installed commands pass --agent and --event, and both are required. wat reads the payload once,
runs every hook that handles the event in module order, merges their responses, writes one
response to stdout and exits with the agent's code. An event that no hook of an enabled module handles writes
no response, warns on stderr and exits 0.

A hook, decode, merge or encode error exits 1, which Claude Code and Cursor treat as fail-open, and
so does an invalid configuration. Without .wat.json every module runs with its defaults. With --fail-closed these failures exit
with the agent's deny code instead: 2 for Claude Code and Cursor. Copilot blocks on exit 1 and
treats exit 2 as a warning, so for Copilot the flag changes nothing. The codes of a successful run
are unchanged.`

// Help returns the long help of wat hook, which Kong prints.
func (Cmd) Help() string { return help }

const exitError = 1

func failClosedExit(agent string) int {
	switch agent {
	case sdkclaude.Dialect:
		return sdkclaude.FailClosedExit
	case sdkcopilot.Dialect:
		return sdkcopilot.FailClosedExit
	case sdkcursor.Dialect:
		return sdkcursor.FailClosedExit
	default:
		return 1
	}
}
