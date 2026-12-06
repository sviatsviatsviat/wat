package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portableposttool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	portablesessionend "github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the native hook constructors for Claude Code.
func Manifest() portable.Adapter {
	return portable.Adapter{
		SessionStart: adapt.EmittingContext(MapSessionStart, sessionstart.Context),
		UserPrompt:   adapt.SilentlyObserving[userpromptsubmit.Output](MapUserPromptSubmit),
		PreCompact:   adapt.SilentlyObserving[precompact.Output](MapPreCompact),
		SessionEnd:   portablesessionend.NativeHook(mapSessionEnd),
		PreTool:      adapt.Emitting(MapPreToolUse, PreToolUseOutput),
		PostTool: adapt.Emitting(MapPostToolUse, portableposttool.NativeOutput(posttooluse.Context, func(out posttooluse.Output, text string) posttooluse.Output {
			return out.WithUpdatedToolOutput(text)
		})),
		PostToolFailure: adapt.EmittingContext(MapPostToolUseFailure, posttoolusefailure.Context),
		SubagentStart:   adapt.SilentlyObserving[subagentstart.Output](MapSubagentStart),
		SubagentStop:    portablestop.NativeHook(MapSubagentStop, subagentstop.FollowUp),
		Stop:            portablestop.NativeHook(MapStop, stopevent.FollowUp),
	}
}
