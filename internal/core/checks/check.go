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
	// ReadsStdin is whether the check judges what Repo.Stdin holds, and so runs
	// only when an argument of wat check selects it.
	ReadsStdin bool

	run func(ctx context.Context, repo *Repo) error
}

// New returns the check "module.name", which calls run.
func New(module, name, summary string, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: fmt.Sprintf("%s.%s", module, name), Summary: summary, run: run}
}

// Run verifies the repository, reporting violations with Repo.Fail, and puts
// "Name: " before each. An error means the check could not be performed.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	first := len(repo.findings)
	err := c.run(ctx, repo)
	for i, finding := range repo.findings[first:] {
		repo.findings[first+i] = fmt.Sprintf("%s: %s", c.Name, finding)
	}
	return err
}
