package guard

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type moduleSettings struct {
	settings.Switch
	Exemptions exemptionSettings `json:"exemptions"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("exemptions", s.Exemptions.Validate())
}
