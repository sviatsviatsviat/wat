package checksapi

import (
	"context"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New; a Check literal has no run function, and Run
// panics.
type Check struct {
	// Name is the "module/check" name of the check, such as "files/size":
	// lower-case hyphenated parts, the second unique within its module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string

	run func(ctx context.Context, repo *Repo) error
	off bool
}

// Enabled reports whether Run verifies the repository: whether the module
// switched the check on. It is true for a Check literal.
func (c Check) Enabled() bool {
	return !c.off
}

// Run verifies the repository, reporting violations with Repo.Fail. An error
// means the check could not be performed. A disabled check does nothing.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	if c.off {
		return nil
	}
	return c.run(ctx, repo)
}
