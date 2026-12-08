package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// watHookDepsFn builds the dependencies of wat hook. Tests replace it to
// supply their own project root, modules and streams.
var watHookDepsFn = func() hookcmd.Deps {
	return hookcmd.Deps{
		Project: project.DefaultDeps(),
		Config:  config.DefaultDeps(),
		Modules: compiledModules(),
		Stdin:   os.Stdin,
		Stdout:  stdout,
		Stderr:  stderr,
	}
}

type hookCmd struct {
	Agent      string `help:"agent that reported the event (claude, copilot, cursor); required"`
	Event      string `help:"native event name the agent reported, for example PreToolUse; required"`
	FailClosed bool   `help:"when wat or a hook fails, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1"`
}

func newHookCmd() command { return &hookCmd{} }

func (c hookCmd) run() int {
	if err := dialect.Validate(c.Agent); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat hook: %v\n", err)
		return exitUsage
	}
	agent := dialect.Parse(c.Agent)
	event := strings.TrimSpace(c.Event)
	if agent == "" || event == "" {
		_, _ = fmt.Fprintln(stderr, "wat hook: --agent and --event are required")
		return exitUsage
	}
	return hookcmd.Run(context.Background(), hookcmd.Config{
		Agent:      agent,
		Event:      event,
		FailClosed: c.FailClosed,
	}, watHookDepsFn())
}
