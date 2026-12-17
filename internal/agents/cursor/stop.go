package cursor

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// StopEvent is the stop event. LoopCount counts this hook's follow-ups from 0;
// check it before returning a follow-up, as loop_limit caps them (default 5).
type StopEvent struct {
	Envelope
	// Status is the stop status: completed, aborted, or error.
	Status string `json:"status"`
	// LoopCount is how many automatic follow-ups this stop hook has already
	// triggered for the conversation (starts at 0). See the StopEvent comment for
	// the hooks.json loop_limit interaction.
	LoopCount int `json:"loop_count"`
}

// Stop is the stop event, whose hooks make Cursor submit text as the next user
// message, up to hooks.json loop_limit.
var Stop = common.NewReasonEvent[StopEvent](Dialect, "stop")

func encodeFollowUpMessage[E any](o *common.ReasonOutput[E]) ([]byte, int, error) {
	return common.EncodeStringField("followup_message", o.Reason())
}
