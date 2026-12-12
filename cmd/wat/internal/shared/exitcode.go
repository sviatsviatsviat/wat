package shared

// Exit codes that more than one command returns.
const (
	// ExitUsage is the code of invalid usage.
	ExitUsage = 1
	// ExitRuntimeFailure is the code of a command that could not do its work.
	ExitRuntimeFailure = 3
)
