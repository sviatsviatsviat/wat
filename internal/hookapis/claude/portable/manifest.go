package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      adapt.Emitting(mapPreToolUse, preToolUseOutput),
		SubagentStop: portablestop.NativeHook(mapSubagentStop, subagentstop.FollowUp),
		Stop:         portablestop.NativeHook(mapStop, stopevent.FollowUp),
	}
}

// Register adds the Manifest of Claude Code to r, the Registry that the composition
// root resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(manifest())
}
