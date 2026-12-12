package checksapi

import (
	"context"
	"fmt"
)

// New returns a check that calls run unless enabled is false. A disabled check
// is still returned, so wat check can tell it from a missing one.
func New(module, name, summary string, enabled bool, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: fmt.Sprintf("%s/%s", module, name), Summary: summary, run: run, off: !enabled}
}

// Finding is one violation reported by a check.
type Finding struct {
	// Check is the Name of the check that reported the finding, such as
	// "files/size".
	Check string
	// Where locates the violation, usually a repository-relative path with an
	// optional line, such as "docs/a.md:3". Empty when the violation has no
	// location.
	Where string
	// Message says what is wrong.
	Message string
}
