package runner

import "context"

// Runner runs the hooks of a Call and returns the exit code: 0 with a warning
// when none apply, 1 on failure.
type Runner func(ctx context.Context, call Call) int
