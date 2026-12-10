package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module("agent-context", "The agent instructions are wired the same way for every agent.", func(src setting.Source) {
		r.AddCheck(checksapi.Plain(src, "agents-import", "CLAUDE.md at the repository root has a line that is exactly "+agentsImport+".", checkAgentsImport))
		r.AddCheck(checksapi.Plain(src, "skills", "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them.", checkSkills))
	})
}
