package dispatch

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// moduleEnv is the module.Env of one enabled module.
type moduleEnv struct {
	root   string
	module string
	checks []module.Check
}

// Root returns the absolute path of the directory that contains .wat/.
func (e moduleEnv) Root() string { return e.root }

// Checks runs the module's enabled checks, in the module's order, through
// checkrun.RunCheck and returns every finding they reported. A check that
// fails does not stop the later ones; the error joins the failures of all of
// them and is nil when every check ran.
func (e moduleEnv) Checks(ctx context.Context) ([]module.Finding, error) {
	var findings []module.Finding
	var errs []error
	for _, c := range e.checks {
		fs, err := checkrun.RunCheck(ctx, e.root, e.module, c)
		findings = append(findings, fs...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return findings, errors.Join(errs...)
}
