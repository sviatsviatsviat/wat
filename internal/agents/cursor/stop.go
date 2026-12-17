package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const stopEventName = "stop"

// StopEvent is the stop event. LoopCount counts this hook's follow-ups from 0;
// check it before StopFollowUp, as loop_limit caps them (default 5).
type StopEvent struct {
	Envelope
	// Status is the stop status: completed, aborted, or error.
	Status string `json:"status"`
	// LoopCount is how many automatic follow-ups this stop hook has already
	// triggered for the conversation (starts at 0). See the StopEvent comment for
	// the hooks.json loop_limit interaction.
	LoopCount int `json:"loop_count"`
}

// StopOutput is the stop and subagentStop response; nil is a no-op. A follow-up
// exits 0 and becomes the next user message. Construct via StopFollowUp or
// SubagentStopFollowUp.
type StopOutput struct {
	followUpMessage string
}

// StopTarget is the target of the stop hook event.
func StopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: stopEventName}
}

// StopFollowUp makes Cursor submit text as the next user message, up to
// hooks.json loop_limit; subagentStop consumes it only when status is
// "completed".
func StopFollowUp(text string) *StopOutput {
	return &StopOutput{followUpMessage: text}
}

func mergeFollowUpMessages(acc, out *StopOutput) *StopOutput {
	return &StopOutput{followUpMessage: common.JoinReasons(acc.followUpMessage, out.followUpMessage)}
}

func encodeFollowUpMessage(o *StopOutput) ([]byte, int, error) {
	return common.EncodeStringField("followup_message", o.followUpMessage)
}
