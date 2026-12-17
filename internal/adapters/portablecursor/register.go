package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the adapter from the portable model to Cursor to r.
func Register(r *composition.Registry) {
	r.RegisterAdapter(common.Portable{
		PreTool:      preTool,
		SubagentStop: common.NativeHook(cursor.SubagentStopTarget(), mapSubagentStop, cursor.SubagentStopFollowUp),
		Stop:         common.NativeHook(cursor.StopTarget(), mapStop, cursor.StopFollowUp),
	}.To(cursor.Dialect))
}
