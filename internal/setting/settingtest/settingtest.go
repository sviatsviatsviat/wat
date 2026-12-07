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

// Unwritable is a settings struct that setting.Write rejects, for testing the
// error: it binds an array of tables "outer" whose elements bind an array of
// tables "inner", and a table cannot be written inside another.
type Unwritable struct {
	// Outer is the array of tables of the settings; its only default element
	// holds the unwritable array.
	Outer []struct{ Inner []string }
}

// Bind declares the keys of Unwritable.
func (u *Unwritable) Bind(b *setting.Binder) {
	setting.Tables(b, "outer", &u.Outer, []struct{ Inner []string }{{}}, "", func(b *setting.Binder, e *struct{ Inner []string }) {
		setting.Tables(b, "inner", &e.Inner, nil, "", func(*setting.Binder, *string) {})
	})
}
