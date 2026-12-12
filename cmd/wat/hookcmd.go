package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/exitstatus"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
)

type hookCmd struct {
	deps       hookcmd.Deps
	Agent      string `help:"agent that reported the event (claude, copilot, cursor); required"`
	Event      string `help:"native event name the agent reported, for example PreToolUse; required"`
	FailClosed bool   `help:"when wat or a hook fails, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1"`
}

func (c hookCmd) Run() error {
	if err := dialect.Validate(c.Agent); err != nil {
		_, _ = fmt.Fprintf(c.deps.Stderr, "wat hook: %v\n", err)
		return exitstatus.Status(exitUsage)
	}
	agent := dialect.Parse(c.Agent)
	event := strings.TrimSpace(c.Event)
	if agent == "" || event == "" {
		_, _ = fmt.Fprintln(c.deps.Stderr, "wat hook: --agent and --event are required")
		return exitstatus.Status(exitUsage)
	}
	return status(hookcmd.Run(context.Background(), hookcmd.Config{
		Agent:      agent,
		Event:      event,
		FailClosed: c.FailClosed,
	}, c.deps))
}

const hookHelp = `Run the hooks of the modules that the repository's .wat.json enables, for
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

func (hookCmd) Help() string { return hookHelp }
