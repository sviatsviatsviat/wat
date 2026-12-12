package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func manifest() portable.Adapter {
	return portable.Adapter{
		PreTool:      adapt.Emitting(mapPreToolUse, preToolUseOutput),
		SubagentStop: subagentStop,
		Stop:         portablestop.NativeHook(mapAgentStop, agentstop.FollowUp),
	}
}

// Register adds the Manifest of GitHub Copilot to r, the Registry that the composition
// root resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(manifest())
}
