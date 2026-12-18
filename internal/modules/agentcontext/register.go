package agentcontext

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, AgentsImport: settings.Switch{Enabled: true}, Skills: defaultSkillsSettings()}
}

// Register adds the module's checks to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	agentsImportSummary := "CLAUDE.md at the repository root has a line that is exactly " + agentsImport + "."
	skillsSummary := "The skills in each of dirs (default " + defaultSkillsDir + ") have a matching name and a description."
	m.AddCheck(s.AgentsImport.Enabled, "agentsImport", agentsImportSummary, checkAgentsImport)
	m.AddCheck(s.Skills.Enabled, "skills", skillsSummary, func(ctx context.Context, repo *checks.Repo) error {
		return checkSkills(ctx, repo, s.Skills)
	})
}

const moduleName = "agentContext"

func checkSkills(_ context.Context, repo *checks.Repo, s skillsSettings) error {
	for _, dir := range s.dirs() {
		if err := checkSkillsDir(repo, dir); err != nil {
			return err
		}
	}
	return nil
}

func defaultSkillsSettings() skillsSettings {
	return skillsSettings{Enabled: true, Dirs: []string{defaultSkillsDir}}
}

const defaultSkillsDir = ".agents/skills"
