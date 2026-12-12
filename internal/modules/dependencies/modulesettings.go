package dependencies

import "github.com/sviatsviatsviat/wat/internal/settings"

type moduleSettings struct {
	Enabled bool         `json:"enabled"`
	Hooks   hookSettings `json:"hooks"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("hooks", s.Hooks.Validate())
}
