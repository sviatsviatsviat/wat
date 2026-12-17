package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Register adds the adapter from the portable model to Claude Code to r.
func Register(r *common.Registry) {
	r.RegisterAdapter(adapters.Portable{
		PreTool:      adapters.Emitting(pretooluse.Target(), mapPreToolUse, preToolUseOutput),
		SubagentStop: adapters.NativeHook(subagentstop.Target(), mapSubagentStop, subagentstop.FollowUp),
		Stop:         adapters.NativeHook(stopevent.Target(), mapStop, stopevent.FollowUp),
	}.To(runtime.Dialect))
}
