package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/runtime"
)

// Register adds the adapter from the portable model to Cursor to r.
func Register(r *common.Registry) {
	r.RegisterAdapter(adapters.Portable{
		PreTool:      preTool,
		SubagentStop: adapters.NativeHook(subagentstop.Target(), mapSubagentStop, subagentstop.FollowUp),
		Stop:         adapters.NativeHook(stopevent.Target(), mapStop, stopevent.FollowUp),
	}.To(runtime.Dialect))
}
