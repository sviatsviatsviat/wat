package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Adapter returns the portable adapter of GitHub Copilot.
func Adapter() portable.Adapter {
	return portable.Adapter{
		PreTool:      adapt.Emitting(mapPreToolUse, preToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         portablestop.NativeHook(mapAgentStop, agentstop.FollowUp),
	}
}
