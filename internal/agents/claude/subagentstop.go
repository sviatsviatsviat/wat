package claude

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

const subagentStopEventName = "SubagentStop"

// SubagentStopEvent is the SubagentStop hook event.
type SubagentStopEvent struct {
	Envelope
	StopActiveFields
}

// SubagentStopTarget is the target of the SubagentStop hook event.
func SubagentStopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: subagentStopEventName}
}

// SubagentStopFollowUp blocks completion with decision "block" and feeds
// reason back to Claude. Gate on StopHookActive before returning it.
func SubagentStopFollowUp(reason string) *StopOutput {
	return &StopOutput{eventName: subagentStopEventName, reason: reason}
}
