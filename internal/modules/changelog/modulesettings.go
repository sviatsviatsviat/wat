package changelog

import "github.com/sviatsviatsviat/wat/internal/settings"

type moduleSettings struct {
	Enabled bool           `json:"enabled"`
	Format  formatSettings `json:"format"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("format", s.Format.Validate())
}
