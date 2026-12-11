package checksapi

import (
	"context"
	"fmt"
)

// New returns the check name of the module module, which runs run unless
// enabled is false. The module decides whether the check is enabled, from its
// settings; a disabled check is still returned, so that wat check can tell it
// from one that does not exist, and its Run does nothing. run closes over the
// check's settings. A nil run makes a check that panics when run.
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
