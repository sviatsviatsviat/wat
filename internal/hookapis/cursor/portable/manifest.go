package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the adapter of Cursor.
func Manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      preTool,
		SubagentStop: portablestop.NativeHook(mapSubagentStop, subagentstop.FollowUp),
		Stop:         portablestop.NativeHook(mapStop, stopevent.FollowUp),
	}
}
