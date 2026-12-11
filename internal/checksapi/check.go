package checksapi

import (
	"context"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New; a Check literal has no run function, and Run
// panics.
type Check struct {
	// Name identifies the check among every check of wat, as the prefix of its
	// findings and a "module/check" argument to wat check: the name of its
	// module and the key of its object in the module's object of .wat.json,
	// joined by "/", such as "files/size". Both parts must be lower-case
	// letters and digits in groups separated by single hyphens, and the key
	// unique within the module.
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
