package main

const (
	exitOK             = 0
	exitUsage          = 1
	exitRuntimeFailure = 3
	exitCheckFailed    = 4
)

// wat hook returns 1 for a failure, or the agent's deny code with
// --fail-closed, and passes through the hooks' codes.
