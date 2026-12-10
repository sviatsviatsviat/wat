// Package settingtest helps the tests of a settings struct read a table into
// it.
package settingtest

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Read reads t into s as setting.Read does for the table at path and returns
// every error it reports joined, or nil when t is valid.
func Read(s setting.Settings, path string, t setting.Table) error {
	return errors.Join(setting.Read(s, path, t)...)
}

// New returns a new S with every key at its default, as setting.Defaults sets
// them, for a type whose pointer implements setting.Settings.
func New[S any, P interface {
	*S
	setting.Settings
}]() P {
	p := P(new(S))
	setting.Defaults(p)
	return p
}
