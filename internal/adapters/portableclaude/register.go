package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/claude/event"
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to Claude Code to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      adapters.Emitting(pretooluse.Target(), mapPreToolUse, preToolUseOutput),
		SubagentStop: common.NativeHook(subagentstop.Target(), mapSubagentStop, subagentstop.FollowUp),
		Stop:         common.NativeHook(stopevent.Target(), mapStop, stopevent.FollowUp),
	}.To(event.Dialect))
}
