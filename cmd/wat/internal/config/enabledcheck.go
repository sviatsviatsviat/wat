package config

import "github.com/sviatsviatsviat/wat/internal/checksapi"

// EnabledCheck is a check the repository turned on, with the options its
// table configures.
type EnabledCheck struct {
	// Check is the enabled check.
	Check checksapi.Check
	// Options is the value Check.Options returned with the keys of the check's
	// table decoded into it, for the runner to give to the check as
	// Repo.Options. It is nil when Check takes no options.
	Options any
}
