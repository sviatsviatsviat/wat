package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/runtime"
)

// Register adds the adapter from the portable model to GitHub Copilot to r.
func Register(r *common.Registry) {
	r.RegisterAdapter(adapters.Portable{
		PreTool:      adapters.Emitting(pretooluse.Target(), mapPreToolUse, preToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         adapters.NativeHook(agentstop.Target(), mapAgentStop, agentstop.FollowUp),
	}.To(runtime.Dialect))
}
