package hookcmd

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Cmd is the wat hook command, whose flags Kong parses into it. New builds one.
type Cmd struct {
	Deps       `kong:"-"`
	Agent      string `help:"agent that reported the event (claude, copilot, cursor); required"`
	Event      string `help:"native event name the agent reported, for example PreToolUse; required"`
	FailClosed bool   `help:"when wat or a hook fails after .wat.json loaded, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1"`
}

// New returns the command that runs hooks of deps.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run runs the hooks. It returns nil or a shared.Status: the agent's code, or 1
// for invalid usage. A failure exits 1, or with FailClosed the agent's deny code.
func (c Cmd) Run() error {
	agent, event := strings.TrimSpace(c.Agent), strings.TrimSpace(c.Event)
	if agent == "" || event == "" {
		_, _ = fmt.Fprintln(c.Stderr, "wat hook: --agent and --event are required")
		return shared.Status(shared.ExitUsage)
	}
	i := slices.IndexFunc(c.Runners, func(r common.Runner) bool { return strings.EqualFold(r.Agent, agent) })
	if i < 0 {
		_, _ = fmt.Fprintf(c.Stderr, "wat hook: unknown agent dialect %q\n", c.Agent)
		return shared.Status(shared.ExitUsage)
	}
	code := c.Runners[i].Run(context.Background(), common.HookCall{
		Root:       c.Root,
		Hooks:      c.Hooks,
		Event:      event,
		FailClosed: c.FailClosed,
		Stdin:      c.Stdin,
		Stdout:     c.Stdout,
		Stderr:     c.Stderr,
	})
	if code != 0 {
		return shared.Status(code)
	}
	return nil
}

const help = `Run the hooks of the modules that the repository's .wat.json enables, for
one native event that an agent reports, reading the event payload from stdin.

Installed commands pass --agent and --event, and both are required. wat reads the payload once,
runs every hook that handles the event in module order, merges their responses, writes one
response to stdout and exits with the agent's code. An event that no hook of an enabled module handles writes
no response, warns on stderr and exits 0.

A hook, decode, merge or encode error exits 1, which Claude Code and Cursor treat as fail-open.
With --fail-closed these failures exit with the agent's deny code instead: 2 for Claude Code and
Cursor. Copilot blocks on exit 1 and treats exit 2 as a warning, so for Copilot the flag changes
nothing. The codes of a successful run are unchanged.

An invalid configuration exits 3 before any hook runs, with or without --fail-closed: Claude Code
and Cursor proceed, and Copilot blocks. Without .wat.json every module runs with its defaults.`

// Help returns the long help of wat hook, which Kong prints.
func (Cmd) Help() string { return help }
