package checksapi

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. It is made by New, or by Plain with a run function; a Check
// literal is not runnable (Valid reports false).
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must satisfy modules.ValidName
	// and be unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string

	// settings are the settings Run uses, created at their defaults by New. It
	// is nil for a check made by Plain.
	settings setting.Settings
	// run verifies the repository with settings. It is nil for a Check literal
	// and for Plain with a nil run.
	run func(ctx context.Context, repo *Repo) error
}

// Bind declares the keys of the check's [checks.<Name>] table other than
// enabled, binding them to the settings that Run uses; a check made by Plain
// declares none. Check implements setting.Settings, so the configuration reads
// the repository's table into the check with setting.Read and wat init writes
// it with setting.Write.
func (c Check) Bind(b *setting.Binder) {
	if c.settings != nil {
		c.settings.Bind(b)
	}
}

// Run verifies the repository with the settings that were read into the check.
// It reports each violation with Repo.Fail and returns nil, even when it found
// violations. A non-nil error means the check could not be performed, for
// example an unreadable file; wat check treats it differently from a finding.
// Run panics when Valid reports false.
func (c Check) Run(ctx context.Context, repo *Repo) error {
	return c.run(ctx, repo)
}

// Valid reports whether c has a function to run, and so can Run: true for a
// check made by New, or by Plain with a non-nil run; false for a Check
// literal.
func (c Check) Valid() bool {
	return c.run != nil
}
