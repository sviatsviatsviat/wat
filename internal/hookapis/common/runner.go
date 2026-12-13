package common

import "context"

// Runner adopts the portable hooks with its agent's manifest and runs those of
// the event. It returns 0 with a warning for none, 1 on failure.
type Runner func(ctx context.Context, call HookCall) int
