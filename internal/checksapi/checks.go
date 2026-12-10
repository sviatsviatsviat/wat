package checksapi

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// New returns the check name with the settings type S, whose pointer P
// implements setting.Settings: the keys of its [checks.<name>] table other than
// enabled are the keys that S.Bind declares. New declares the check to src,
// the Source of the check's module, binds the settings once through it, and
// run receives them, never nil, and must not modify them. The check's Name is
// name qualified by the module that src names, and it is enabled when src
// switches it on.
func New[S any, P interface {
	*S
	setting.Settings
}](src setting.Source, name, summary string, run func(ctx context.Context, repo *Repo, s P) error) Check {
	s := P(new(S))
	on := src.Check(name, summary, s)
	return Check{
		Name:    qualified(src, name),
		Summary: summary,
		run:     func(ctx context.Context, repo *Repo) error { return run(ctx, repo, s) },
		off:     !on,
	}
}

// Finding is one violation reported by a check.
type Finding struct {
	// Check is the Name of the check that reported the finding, such as
	// "files/size".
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
// counterpart of New for a check that has nothing to configure, and like New
// declares itself to src and takes its qualified Name and whether it is
// enabled from it. A nil run makes a check that panics when run.
func Plain(src setting.Source, name, summary string, run func(ctx context.Context, repo *Repo) error) Check {
	on := src.Check(name, summary, nil)
	return Check{Name: qualified(src, name), Summary: summary, run: run, off: !on}
}

// qualified returns the Name of the check name of the module of src:
// "<module>/<name>".
func qualified(src setting.Source, name string) string {
	return fmt.Sprintf("%s/%s", src.Name(), name)
}
