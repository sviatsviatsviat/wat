package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its checks.
	Enabled bool `json:"enabled"`
	// AgentsImport holds the switch of the agents-import check.
	AgentsImport settings.Switch `json:"agents-import"`
	// Skills holds the switch of the skills check.
	Skills settings.Switch `json:"skills"`
}

// defaultSettings returns the settings of a repository that configures
// nothing: the module and its checks are enabled.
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

// moduleName names the module: its key in .wat.json.
const moduleName = "agent-context"
