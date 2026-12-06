package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portableposttool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	portablesessionend "github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the native hook constructors for GitHub Copilot.
func Manifest() portable.Adapter {
	return portable.Adapter{
		SessionStart:    adapt.EmittingContext(MapSessionStart, sessionstart.Context),
		UserPrompt:      adapt.Observing(MapUserPromptSubmitted),
		PreCompact:      adapt.Observing(MapPreCompact),
		SessionEnd:      portablesessionend.NativeHook(mapSessionEnd),
		PreTool:         adapt.Emitting(MapPreToolUse, PreToolUseOutput),
		PostTool:        adapt.Emitting(MapPostToolUse, portableposttool.NativeOutput(posttooluse.Context, posttooluse.Output.WithModifiedResult)),
		PostToolFailure: adapt.EmittingContext(MapPostToolUseFailure, posttoolusefailure.Context),
		SubagentStart:   adapt.SilentlyObserving[subagentstart.Output](MapSubagentStart),
		SubagentStop:    subagentStop,
		Stop:            portablestop.NativeHook(MapAgentStop, agentstop.FollowUp),
	}
}
