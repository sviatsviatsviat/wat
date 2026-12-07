package main

import (
	"flag"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
)

func addAgentFlag(fs *flag.FlagSet, f *sharedFlags) {
	fs.StringVar(&f.agent, "agent", "", "agent that reported the event (claude, copilot, cursor); required")
}

func addEventFlag(fs *flag.FlagSet, f *sharedFlags) {
	fs.StringVar(&f.event, "event", "", "native event name the agent reported, for example PreToolUse; required")
}

func addFailClosedFlag(fs *flag.FlagSet, f *sharedFlags) {
	fs.BoolVar(&f.failClosed, "fail-closed", false, "when wat or a hook fails, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1")
}

func validateAgent(agent string) error {
	return dialect.Validate(agent)
}

func validateSharedFlags(cmd string, f *sharedFlags) int {
	if f == nil {
		return exitOK
	}
	if err := validateAgent(f.agent); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat %s: %v\n", cmd, err)
		return exitUsage
	}
	return exitOK
}
