package claude

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// StopEvent is the Stop hook event.
type StopEvent struct {
	Envelope
	StopActiveFields
}

// Stop is the Stop event, whose hooks block completion and feed a reason back
// to Claude; gate on StopHookActive first. Every Stop hook still runs, and
// reasons are joined.
var Stop = common.NewReasonEvent[StopEvent](Dialect, "Stop")
