package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      preTool,
		SubagentStop: portablestop.NativeHook(mapSubagentStop, subagentstop.FollowUp),
		Stop:         portablestop.NativeHook(mapStop, stopevent.FollowUp),
	}
}

// Register adds the Manifest of Cursor to r, the Registry that the composition
// root resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(manifest())
}
