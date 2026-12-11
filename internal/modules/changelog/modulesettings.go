package changelog

import "github.com/sviatsviatsviat/wat/internal/settings"

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its check.
	Enabled bool `json:"enabled"`
	// Format holds the settings of the format check.
	Format formatSettings `json:"format"`
}

// Validate reports the problems of the format check's settings.
func (s *moduleSettings) Validate() error {
	return settings.Field("format", s.Format.Validate())
}
