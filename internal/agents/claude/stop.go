package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const stopEventName = "Stop"

// StopEvent is the Stop hook event.
type StopEvent struct {
	Envelope
	StopActiveFields
}

// StopOutput is the response for Stop and SubagentStop events.
// Construct via StopFollowUp or SubagentStopFollowUp. A nil value is a no-op.
type StopOutput struct {
	eventName string
	reason    string
}

// StopTarget is the target of the Stop hook event.
func StopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: stopEventName}
}

// StopFollowUp blocks completion and feeds reason back to Claude; gate on
// StopHookActive first. Every Stop hook still runs, and reasons are joined.
func StopFollowUp(reason string) *StopOutput {
	return &StopOutput{eventName: stopEventName, reason: reason}
}

func mergeFollowUps(acc, out *StopOutput) *StopOutput {
	return &StopOutput{eventName: acc.eventName, reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeFollowUp(o *StopOutput) ([]byte, int, error) {
	return marshalHookOutput(o.eventName, func(top, _ map[string]any) {
		top["decision"] = "block"
		if o.reason != "" {
			top["reason"] = o.reason
		}
	})
}
