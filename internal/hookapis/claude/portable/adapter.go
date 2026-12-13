package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Adapter returns the portable adapter of Claude Code.
func Adapter() portable.Adapter {
	return portable.Adapter{
		PreTool:      adapt.Emitting(mapPreToolUse, preToolUseOutput),
		SubagentStop: portablestop.NativeHook(mapSubagentStop, subagentstop.FollowUp),
		Stop:         portablestop.NativeHook(mapStop, stopevent.FollowUp),
	}
}
