package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type moduleSettings struct {
	settings.Switch
	AgentsImport settings.Switch `json:"agentsImport"`
	Skills       settings.Switch `json:"skills"`
}

func defaultSettings() moduleSettings {
	on := settings.Switch{Enabled: true}
	return moduleSettings{Enabled: true, AgentsImport: on, Skills: on}
}

// Register adds the module's checks to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), nil)
	agentsImportSummary := "CLAUDE.md at the repository root has a line that is exactly " + agentsImport + "."
	skillsSummary := "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them."
	m.AddCheck(s.AgentsImport.Enabled, "agentsImport", agentsImportSummary, checkAgentsImport)
	m.AddCheck(s.Skills.Enabled, "skills", skillsSummary, checkSkills)
}

const moduleName = "agentContext"
