package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to GitHub Copilot to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      adapters.Emitting(copilot.PreToolUseTarget(), mapPreToolUse, preToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         common.NativeHook(copilot.AgentStopTarget(), mapAgentStop, copilot.AgentStopFollowUp),
	}.To(copilot.Dialect))
}
