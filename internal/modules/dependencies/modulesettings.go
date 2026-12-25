package dependencies

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type moduleSettings struct {
	settings.Switch
	Added addedSettings `json:"added"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("added", s.Added.Validate())
}
