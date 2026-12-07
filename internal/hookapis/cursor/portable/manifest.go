package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablesessionend "github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Manifest returns the native hook constructors for Cursor.
func Manifest() portable.Adapter {
	return portable.Adapter{
		SessionStart:    adapt.EmittingContext(MapSessionStart, sessionstart.Context),
		UserPrompt:      adapt.Observing(MapBeforeSubmitPrompt),
		PreCompact:      adapt.Observing(MapPreCompact),
		SessionEnd:      portablesessionend.NativeHook(mapSessionEnd),
		PreTool:         preTool,
		PostTool:        postTool,
		PostToolFailure: postToolFailure,
		SubagentStart:   adapt.Observing(MapSubagentStart),
		SubagentStop:    portablestop.NativeHook(MapSubagentStop, subagentstop.FollowUp),
		Stop:            portablestop.NativeHook(MapStop, stopevent.FollowUp),
	}
}
