package dependencies

import "github.com/sviatsviatsviat/wat/internal/settings"

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module's hook is active.
	Enabled bool `json:"enabled"`
	// Hooks holds the settings of the module's hook.
	Hooks hookSettings `json:"hooks"`
}

// Validate reports the problems of the hook's settings.
func (s *moduleSettings) Validate() error {
	return settings.Field("hooks", s.Hooks.Validate())
}
