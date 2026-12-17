package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/event"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to GitHub Copilot to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      adapters.Emitting(pretooluse.Target(), mapPreToolUse, preToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         common.NativeHook(agentstop.Target(), mapAgentStop, agentstop.FollowUp),
	}.To(event.Dialect))
}
