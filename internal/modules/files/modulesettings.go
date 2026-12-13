package files

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type moduleSettings struct {
	settings.Switch
	Size sizeSettings `json:"size"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("size", s.Size.Validate())
}
