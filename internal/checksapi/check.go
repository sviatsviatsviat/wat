package checksapi

import (
	"context"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New, or by Plain with a run function; a Check
// literal has no run function, and Run panics.
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must be named like a module (lower-case letters and digits in groups separated by single hyphens)
	// and be unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string

	// run verifies the repository with the settings the check was built
	// with. It is nil for a Check literal and for Plain with a nil run.
	run func(ctx context.Context, repo *Repo) error
	// off is set by Disable.
	off bool
}

// Disable returns c switched off, which the module does when the repository
// has not enabled the check: Run then does nothing and Enabled reports false.
func (c Check) Disable() Check {
	c.off = true
	return c
}

// Enabled reports whether Run verifies the repository. It is false for a check
// that Disable switched off, and true otherwise, also for a Check literal.
func (c Check) Enabled() bool {
	return !c.off
}

// Run verifies the repository with the settings the check was built with. It
// reports each violation with Repo.Fail and returns nil, even when it found
// violations. A non-nil error means the check could not be performed, for
// example an unreadable file; wat check treats it differently from a finding.
// Run panics for a check without a run function, which is a bug in the module
// that made it. A disabled check does nothing and returns nil.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	if c.off {
		return nil
	}
	return c.run(ctx, repo)
}
