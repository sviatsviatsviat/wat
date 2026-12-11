package hooktest

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Check is a check of a test module.
type Check struct {
	// Name is the name of the check in its module, and its key in the module's
	// object of the configuration.
	Name string
	// Run verifies the repository, as checksapi.Check.Run does. Nil makes a
	// check that panics when run.
	Run func(ctx context.Context, repo *checksapi.Repo) error
}
