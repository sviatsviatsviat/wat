package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module's checks, which are enabled by default, to r.
func Register(r *modules.Registry) {
	agentsImportSummary := "CLAUDE.md at the repository root has a line that is exactly " + agentsImport + "."
	skillsSummary := "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them."
	r.Module("agent-context", true, func(src setting.Source) {
		r.AddCheck(checksapi.Plain(src, "agents-import", agentsImportSummary, checkAgentsImport))
		r.AddCheck(checksapi.Plain(src, "skills", skillsSummary, checkSkills))
	})
}
