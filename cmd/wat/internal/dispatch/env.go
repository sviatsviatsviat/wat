package dispatch

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
)

// moduleEnv is the common.Env of one enabled module.
type moduleEnv struct {
	root   string
	module string
	checks []config.EnabledCheck
	// settings is config.Enabled.Settings: nil when the module takes none.
	settings setting.Settings
}

// Root returns the absolute path of the directory that contains .wat/.
func (e moduleEnv) Root() string { return e.root }

// Settings returns the module's hook settings as the configuration read
// them, or nil when the module takes none. It returns the nil interface, not
// an interface that holds a nil settings, so that common.SettingsOf fails for a
// module without settings.
func (e moduleEnv) Settings() any {
	if e.settings == nil {
		return nil
	}
	return e.settings
}

// Checks runs the module's enabled checks, in the module's order, through
// checkrun.RunCheck and returns every finding they reported. A check that
// fails does not stop the later ones; the error joins the failures of all of
// them and is nil when every check ran.
func (e moduleEnv) Checks(ctx context.Context) ([]checksapi.Finding, error) {
	var findings []checksapi.Finding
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
