package main

// CLI exit codes for the wat command.
const (
	exitOK             = 0
	exitUsage          = 1
	exitRuntimeFailure = 3
	exitCheckFailed    = 4
)

// wat hook returns 1 for a failure, or with --fail-closed the agent's deny
// code (2 for Claude Code and Cursor, 1 for Copilot), and passes through the
// codes of the hooks it runs.
