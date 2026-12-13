package dependencies

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type moduleSettings struct {
	settings.Switch
	Hooks hookSettings `json:"hooks"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("hooks", s.Hooks.Validate())
}
