package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	agentsImportSummary := "CLAUDE.md at the repository root has a line that is exactly " + agentsImport + "."
	skillsSummary := "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them."
	file := setting.Template{Name: "agent-context", Header: "The agent instructions are wired the same way for every agent."}
	file.Check("agents-import", agentsImportSummary, nil)
	file.Check("skills", skillsSummary, nil)
	r.Module(file, func(src setting.Source) {
		r.AddCheck(checksapi.Plain(src, "agents-import", agentsImportSummary, checkAgentsImport))
		r.AddCheck(checksapi.Plain(src, "skills", skillsSummary, checkSkills))
	})
}
