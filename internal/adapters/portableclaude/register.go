package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to Claude Code to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      adapters.Emitting(claude.PreToolUseTarget(), mapPreToolUse, preToolUseOutput),
		SubagentStop: common.NativeHook(claude.SubagentStopTarget(), mapSubagentStop, claude.SubagentStopFollowUp),
		Stop:         common.NativeHook(claude.StopTarget(), mapStop, claude.StopFollowUp),
	}.To(claude.Dialect))
}
