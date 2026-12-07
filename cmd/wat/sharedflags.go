package main

import (
	"flag"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
)

// sharedFlags holds CLI flags reused across subcommands. Each field holds the
// parsed value of its flag, or the flag's default when the command line does
// not set it or the subcommand does not register it.
type sharedFlags struct {
	agent      string
	event      string
	failClosed bool
}

// bind registers the flags on fs, which then parses into f.
func (f *sharedFlags) bind(fs *flag.FlagSet) {
	fs.StringVar(&f.agent, "agent", "", "agent that reported the event (claude, copilot, cursor); required")
	fs.StringVar(&f.event, "event", "", "native event name the agent reported, for example PreToolUse; required")
	fs.BoolVar(&f.failClosed, "fail-closed", false, "when wat or a hook fails, exit with the agent's deny code (2 for Claude Code and Cursor; Copilot already blocks on 1) instead of 1")
}

// validate checks the parsed values and returns exitOK, or reports an invalid
// one on stderr under the subcommand cmd and returns exitUsage. A nil f, of a
// subcommand without these flags, is valid.
func (f *sharedFlags) validate(cmd string) int {
	if f == nil {
		return exitOK
	}
	if err := dialect.Validate(f.agent); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat %s: %v\n", cmd, err)
		return exitUsage
	}
	return exitOK
}
