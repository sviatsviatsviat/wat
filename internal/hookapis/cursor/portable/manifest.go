package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the native hook constructors for Cursor.
func Manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      preTool,
		SubagentStop: portablestop.NativeHook(MapSubagentStop, subagentstop.FollowUp),
		Stop:         portablestop.NativeHook(MapStop, stopevent.FollowUp),
	}
}

// Register adds the Manifest of Cursor to r, the Registry that the composition
// root resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(Manifest())
}
