package settingstest

import (
	"encoding/json/jsontext"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Config is a settings.Config for tests: it merges the JSON object of each of
// Modules over the settings it is given, with settings.Decode, and records the
// names and the problems. A module that Modules omits, and the zero Config,
// yield the defaults.
type Config struct {
	// Modules holds the JSON object of each module, by name. Nil holds none.
	Modules map[string]string
	// Asked lists the name of each call of BindSettings, in order, repeats included.
	Asked []string
	// Errs collects every problem that a decode reported, in order.
	Errs []error
}

// BindSettings appends name to Asked and merges the object of name over s.
func (c *Config) BindSettings(name string, s any) {
	c.Asked = append(c.Asked, name)
	if err := settings.Decode(name, jsontext.Value(c.Modules[name]), s); err != nil {
		c.Errs = append(c.Errs, err)
	}
}
