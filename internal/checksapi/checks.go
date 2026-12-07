package checksapi

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Check is one verification of a repository, run by wat check in CI and
// locally. A check without settings is a literal that sets Name, Summary and
// Run; a check with settings is created by New.
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must satisfy modules.ValidName
	// and be unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string
	// Run verifies the repository of a check without settings. It reports each
	// violation with Repo.Fail and returns nil, even when it found violations.
	// A non-nil error means the check could not be performed, for example an
	// unreadable file; wat check treats it differently from a finding. It is
	// nil for a check made by New, which wat runs through Instance.
	Run func(ctx context.Context, repo *Repo) error

	// instantiate creates the settings of a check made by New together with
	// the run function that reads them. It is nil for a check without
	// settings.
	instantiate func() (setting.Settings, func(ctx context.Context, repo *Repo) error)
}

// New returns the check name with the settings type S, whose pointer P
// implements setting.Settings: the keys of its [checks.<name>] table other than
// enabled are the keys that S.Bind declares. run receives the settings the
// repository configured, never nil, and must not modify them.
func New[S any, P interface {
	*S
	setting.Settings
}](name, summary string, run func(ctx context.Context, repo *Repo, s P) error) Check {
	return Check{
		Name:    name,
		Summary: summary,
		instantiate: func() (setting.Settings, func(context.Context, *Repo) error) {
			s := setting.New[S, P]()
			return s, func(ctx context.Context, repo *Repo) error { return run(ctx, repo, s) }
		},
	}
}

// Instance returns a new instance of the check: its settings at their
// defaults, which the caller reads the repository's table into, and the
// function that runs the check with those settings. The settings are nil for a
// check without settings. The function is nil when the check has no Run and
// was not made by New.
func (c Check) Instance() (setting.Settings, func(ctx context.Context, repo *Repo) error) {
	if c.instantiate != nil {
		return c.instantiate()
	}
	return nil, c.Run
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
