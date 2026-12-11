package hooktest

import "github.com/sviatsviatsviat/wat/internal/settings"

// moduleSettings are the settings of a Module: its enabled key and the
// switch of each check the configuration names.
type moduleSettings struct {
	Enabled bool                       `json:"enabled"`
	Checks  map[string]settings.Switch `json:",embed"`
}
