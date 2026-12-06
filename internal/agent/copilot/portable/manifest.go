package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/portable"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portableposttool "github.com/sviatsviatsviat/wat/internal/portable/posttool"
	portablesessionend "github.com/sviatsviatsviat/wat/internal/portable/sessionend"
	portablestop "github.com/sviatsviatsviat/wat/internal/portable/stop"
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
