package checksapi

import (
	"context"
	"fmt"
)

// New returns the check "module.name", which calls run.
func New(module, name, summary string, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: fmt.Sprintf("%s.%s", module, name), Summary: summary, run: run}
}
