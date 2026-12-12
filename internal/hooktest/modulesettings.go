package hooktest

import "github.com/sviatsviatsviat/wat/internal/settings"

type moduleSettings struct {
	settings.Switch
	Checks map[string]settings.Switch `json:",embed"`
}
