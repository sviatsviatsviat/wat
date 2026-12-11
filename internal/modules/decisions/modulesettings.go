package decisions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its check and its hooks.
	Enabled bool `json:"enabled"`
	// Records holds the settings of the records check.
	Records recordsSettings `json:"records"`
	// Hooks holds the settings of the module's hooks.
	Hooks guardSettings `json:"hooks"`
}

// Validate reports the problems of the check's and the hooks' settings.
func (s *moduleSettings) Validate() error {
	return errors.Join(
		settings.Field("records", s.Records.Validate()),
		settings.Field("hooks", s.Hooks.Validate()),
	)
}
