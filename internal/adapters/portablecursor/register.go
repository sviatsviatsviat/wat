package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to Cursor to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      preTool,
		SubagentStop: common.NativeHook(subagentstop.Target(), mapSubagentStop, subagentstop.FollowUp),
		Stop:         common.NativeHook(stopevent.Target(), mapStop, stopevent.FollowUp),
	}.To(event.Dialect))
}
