package checksapi

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// New returns the check name with the settings type S, whose pointer P
// implements setting.Settings: the keys of its [checks.<name>] table other than
// enabled are the keys that S.Bind declares. New creates the settings once per
// call, at their defaults; the check's Bind reads the repository's table into
// them, and run receives them, never nil, and must not modify them.
func New[S any, P interface {
	*S
	setting.Settings
}](name, summary string, run func(ctx context.Context, repo *Repo, s P) error) Check {
	s := setting.New[S, P]()
	return Check{
		Name:     name,
		Summary:  summary,
		settings: s,
		run:      func(ctx context.Context, repo *Repo) error { return run(ctx, repo, s) },
	}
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

// Plain returns the check name without settings: its [checks.<name>] table
// holds only enabled, and wat calls run with the repository alone. It is the
// counterpart of New for a check that has nothing to configure. A nil run makes
// a check that Valid rejects.
func Plain(name, summary string, run func(ctx context.Context, repo *Repo) error) Check {
	return Check{Name: name, Summary: summary, run: run}
}
