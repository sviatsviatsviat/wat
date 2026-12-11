package files

import "github.com/sviatsviatsviat/wat/internal/settings"

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its check.
	Enabled bool `json:"enabled"`
	// Size holds the settings of the size check.
	Size sizeSettings `json:"size"`
}

// Validate reports the problems of the size check's settings.
func (s *moduleSettings) Validate() error {
	return settings.Field("size", s.Size.Validate())
}
