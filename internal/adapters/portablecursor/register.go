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
		PostTool:     common.NativePostTool(cursor.PostToolUse.Target(), mapPostToolUse, cursor.PostToolUse.Output),
		SubagentStop: common.NativeHook(cursor.SubagentStop.Target(), mapSubagentStop, cursor.SubagentStop.Output),
		Stop:         common.NativeHook(cursor.Stop.Target(), mapStop, cursor.Stop.Output),
	}.To(cursor.Dialect))
}
