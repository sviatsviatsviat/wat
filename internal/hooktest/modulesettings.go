package hooktest

import "github.com/sviatsviatsviat/wat/internal/settings"

type moduleSettings struct {
	Enabled bool                       `json:"enabled"`
	Checks  map[string]settings.Switch `json:",embed"`
}
