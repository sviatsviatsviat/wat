package checksapi

import (
	"context"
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

	run func(ctx context.Context, repo *Repo) error
}

// Run verifies the repository, reporting violations with Repo.Fail. An error
// means the check could not be performed.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	return c.run(ctx, repo)
}
