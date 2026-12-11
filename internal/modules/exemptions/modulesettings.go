package exemptions

import "github.com/sviatsviatsviat/wat/internal/settings"

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module's hooks are active.
	Enabled bool `json:"enabled"`
	// Hooks holds the settings of the module's hooks.
	Hooks hookSettings `json:"hooks"`
}

// Validate reports the problems of the hooks' settings.
func (s *moduleSettings) Validate() error {
	return settings.Field("hooks", s.Hooks.Validate())
}
