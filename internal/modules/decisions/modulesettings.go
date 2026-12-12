package decisions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

type moduleSettings struct {
	Enabled bool            `json:"enabled"`
	Records recordsSettings `json:"records"`
	Hooks   guardSettings   `json:"hooks"`
}

func (s *moduleSettings) Validate() error {
	return errors.Join(
		settings.Field("records", s.Records.Validate()),
		settings.Field("hooks", s.Hooks.Validate()),
	)
}
