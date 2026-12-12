package files

import "github.com/sviatsviatsviat/wat/internal/settings"

type moduleSettings struct {
	Enabled bool         `json:"enabled"`
	Size    sizeSettings `json:"size"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("size", s.Size.Validate())
}
