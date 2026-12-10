package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the native hook constructors for GitHub Copilot.
func Manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      adapt.Emitting(MapPreToolUse, PreToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         portablestop.NativeHook(MapAgentStop, agentstop.FollowUp),
	}
}

// Register adds the Manifest of GitHub Copilot to r, the Registry that the composition
// root resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(Manifest())
}
