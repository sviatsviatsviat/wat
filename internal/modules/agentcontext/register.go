package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type moduleSettings struct {
	Enabled      bool            `json:"enabled"`
	AgentsImport settings.Switch `json:"agents-import"`
	Skills       settings.Switch `json:"skills"`
}

func defaultSettings() moduleSettings {
	on := settings.Switch{Enabled: true}
	return moduleSettings{Enabled: true, AgentsImport: on, Skills: on}
}

// Register adds the module's checks to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	agentsImportSummary := "CLAUDE.md at the repository root has a line that is exactly " + agentsImport + "."
	skillsSummary := "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them."
	r.AddCheck(checksapi.New(moduleName, "agents-import", agentsImportSummary, s.Enabled && s.AgentsImport.Enabled, checkAgentsImport))
	r.AddCheck(checksapi.New(moduleName, "skills", skillsSummary, s.Enabled && s.Skills.Enabled, checkSkills))
}

const moduleName = "agent-context"
