package common

import "context"

// Runner runs the portable hooks of a HookCall and returns the exit code: 0
// with a warning when none apply, 1 on failure.
type Runner func(ctx context.Context, call HookCall) int
