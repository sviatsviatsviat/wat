package claude

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// SubagentStopEvent is the SubagentStop hook event.
type SubagentStopEvent struct {
	Envelope
	StopActiveFields
}

// SubagentStop is the SubagentStop event, whose hooks block completion with
// decision "block" and feed a reason back to Claude. Gate on StopHookActive
// first.
var SubagentStop = common.NewReasonEvent[SubagentStopEvent](Dialect, "SubagentStop")
