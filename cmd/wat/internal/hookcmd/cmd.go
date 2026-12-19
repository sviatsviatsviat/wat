package hookcmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/runner"
)

// Cmd is the wat hook command, whose flags Kong parses into it. New builds one.
type Cmd struct {
	Deps       `kong:"-"`
	Agent      string `help:"agent that reported the event (claude, copilot, cursor, git); required"`
	Event      string `help:"native event name the agent reported, for example PreToolUse; required"`
	FailClosed bool   `help:"when wat or a hook fails after .wat.json loaded, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1"`
}

// New returns the command that runs hooks of deps.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run invokes the selected agent's hook runner. It returns an error for invalid usage.
func (c Cmd) Run() error {
	agent, event := strings.TrimSpace(c.Agent), strings.TrimSpace(c.Event)
	if agent == "" || event == "" {
		return errors.New("wat hook: --agent and --event are required")
	}
	run, ok := c.GetRunner(agent)
	if !ok {
		return fmt.Errorf("wat hook: unknown agent dialect %q", c.Agent)
	}
	code := run(context.Background(), runner.Call{
		Root:       c.Root,
		WorkTree:   c.WorkTree,
		Hooks:      c.GetHooks(agent),
		Event:      event,
		FailClosed: c.FailClosed,
		Stdin:      c.Stdin,
		Stdout:     c.Stdout,
		Stderr:     c.Stderr,
	})
	c.SetResult(code)
	return nil
}

const help = `Run the hooks of the modules that the repository's .wat.json enables, for
one native event that an agent reports, reading the event payload from stdin.

Installed commands pass --agent and --event, and both are required. wat reads the payload once,
runs every hook that handles the event in module order, merges their responses, writes one
response to stdout and exits with the agent's code. An event that no hook of an enabled module handles writes
no response, warns on stderr and exits 0.

The hooks work on the git work tree that holds the "cwd" of the payload, so that an agent in a
linked worktree is checked there. Without a "cwd", or when it is outside the repository of the
current directory, they work on the current directory. .wat.json is still read from the current directory.
A hook that judges an edited file, such as a PreTool guard, uses the work tree that holds that file,
which for a file of the main checkout is not the one of the "cwd".

A hook, decode, merge or encode error exits 1. With --fail-closed these failures exit with the
agent runner's deny code (2 for Claude Code and Cursor, 1 for Copilot).

git counts as an agent whose events are its own hooks. wat install does not install them: a
repository's hook script runs wat itself. For commit-msg the payload is the message, and an
exit of 1 aborts the commit: wat hook --agent git --event commit-msg <"$1"

An invalid configuration exits 1 before any hook runs, with or without --fail-closed.
Without .wat.json every module runs with its defaults.`

// Help returns the long help of wat hook, which Kong prints.
func (Cmd) Help() string { return help }
