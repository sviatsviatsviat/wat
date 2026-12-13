package common

import "context"

// Runner adapts the portable hooks with its agent's adapter and runs those of
// the event. It returns 0 with a warning for none, 1 on failure.
type Runner func(ctx context.Context, call HookCall) int
