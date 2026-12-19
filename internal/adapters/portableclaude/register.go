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
		PreTool:      adapters.Emitting(claude.PreToolUse.Target(), mapPreToolUse, preToolUseOutput),
		PostTool:     common.NativePostTool(claude.PostToolUse.Target(), mapPostToolUse, claude.PostToolUse.Output),
		SubagentStop: common.NativeHook(claude.SubagentStop.Target(), mapSubagentStop, claude.SubagentStop.Output),
		Stop:         common.NativeHook(claude.Stop.Target(), mapStop, claude.Stop.Output),
	}.To(claude.Dialect))
}
