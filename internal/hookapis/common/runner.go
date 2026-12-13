package common

import "context"

// Runner is an agent's handler for wat hook: it adopts the portable hooks into
// the agent's native ones and runs those of the event that the agent reports.
type Runner interface {
	// Run runs the targeting hooks in order and returns the exit code: 0 with a
	// warning when there are none, and on failure 1, or the deny code if
	// fail-closed.
	Run(ctx context.Context, call HookCall) int
}
