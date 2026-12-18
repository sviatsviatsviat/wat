package agentcontext

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type moduleSettings struct {
	settings.Switch
	AgentsImport settings.Switch `json:"agentsImport"`
	Skills       skillsSettings  `json:"skills"`
}

func (s *moduleSettings) Validate() error {
	return settings.Field("skills", s.Skills.Validate())
}
