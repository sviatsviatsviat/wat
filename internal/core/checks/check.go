package checks

import (
	"context"
	"fmt"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New; a Check literal has no run function, and Run
// panics.
type Check struct {
	// Name is the "module.check" name of the check, such as "files.size":
	// lowerCamelCase parts, the second unique within its module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string
	// Branch is whether the check judges what the branch changed since
	// Repo.Base. Its rules are then those that the base holds, not the branch.
	Branch bool

	run func(ctx context.Context, repo *Repo) error
}

// New returns the check "module.name", which calls run.
func New(module, name, summary string, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: fmt.Sprintf("%s.%s", module, name), Summary: summary, run: run}
}

// Run verifies the repository, reporting with Repo.Fail and Repo.Warn, and
// names the check in each report. An error means the check could not be
// performed.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	first, firstWarning := len(repo.findings), len(repo.warnings)
	err := c.run(ctx, repo)
	for i, finding := range repo.findings[first:] {
		repo.findings[first+i] = fmt.Sprintf("%s: %s", c.Name, finding)
	}
	for i := range repo.warnings[firstWarning:] {
		repo.warnings[firstWarning+i].Check = c.Name
	}
	return err
}
