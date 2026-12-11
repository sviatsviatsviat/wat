package settingstest

import (
	"encoding/json/jsontext"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Config is a settings.Config for tests. The zero Config yields the defaults.
type Config struct {
	// Modules holds the JSON object of each module, by name. Nil holds none.
	Modules map[string]string
	// Asked lists the name of each BindSettings call, in order.
	Asked []string
	// Errs holds the decode problems, in order.
	Errs []error
}

// BindSettings records name and decodes Modules[name] over s.
func (c *Config) BindSettings(name string, s any) {
	c.Asked = append(c.Asked, name)
	if err := settings.Decode(name, jsontext.Value(c.Modules[name]), s); err != nil {
		c.Errs = append(c.Errs, err)
	}
}
