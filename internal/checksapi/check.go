package checksapi

import (
	"context"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New; a Check literal has no run function, and Run
// panics.
type Check struct {
	// Name identifies the check among every check of wat: it prefixes its
	// findings and is a "module/check" argument to wat check. It joins the
	// module's name and the check's key in .wat.json, such as "files/size".
	// Both are lower-case letters and digits in hyphen-separated groups; the
	// key is unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string

	// run verifies the repository with the settings the check was built
	// with. It is nil for a Check literal and for New with a nil run.
	run func(ctx context.Context, repo *Repo) error
	// off is set when the module did not switch the check on.
	off bool
}

// Enabled reports whether Run verifies the repository: whether the module
// switched the check on. It is true for a Check literal.
func (c Check) Enabled() bool {
	return !c.off
}

// Run verifies the repository with the settings the check was built with. It
// reports each violation with Repo.Fail and returns nil even when it found
// some; a non-nil error means the check could not be performed, such as for an
// unreadable file. A disabled check does nothing. Run panics without a run
// function.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	if c.off {
		return nil
	}
	return c.run(ctx, repo)
}
