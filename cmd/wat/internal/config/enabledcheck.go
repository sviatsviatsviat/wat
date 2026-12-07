package config

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// EnabledCheck is a check the repository turned on, bound to the settings its
// table configures.
type EnabledCheck struct {
	// Check is the enabled check.
	Check checksapi.Check
	// Run runs Check with the settings that its table configures: the
	// function that Check.Instance returned. It is never nil for a check that
	// Load returned.
	Run func(ctx context.Context, repo *checksapi.Repo) error
}
