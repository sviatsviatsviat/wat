package checksapi

import (
	"context"
	"fmt"
)

// New returns a check that calls run unless enabled is false. A disabled check
// is still returned, so wat check can tell it from a missing one.
func New(module, name, summary string, enabled bool, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: fmt.Sprintf("%s.%s", module, name), Summary: summary, run: run, off: !enabled}
}
