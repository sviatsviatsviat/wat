package checksapi

import "context"

// Check is one verification of a repository, run by wat check in CI and
// locally.
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must satisfy modules.ValidName
	// and be unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string
	// Run verifies the repository. It reports each violation with
	// Repo.Fail and returns nil, even when it found violations. A non-nil
	// error means the check could not be performed, for example an
	// unreadable file; wat check treats it differently from a finding.
	// Run must be non-nil.
	Run func(ctx context.Context, repo *Repo) error
}

// Finding is one violation reported by a check.
type Finding struct {
	// Module is the name of the module that owns the check.
	Module string
	// Check is the name of the check that reported the finding.
	Check string
	// Where locates the violation, usually a repository-relative path with an
	// optional line, such as "docs/a.md:3". Empty when the violation has no
	// location.
	Where string
	// Message says what is wrong.
	Message string
}
