package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Responder joins the messages of every hook's Output, as a follow-up keeps the
// agent working: the remaining hooks still run. It serves stop and
// subagentStop.
func Responder() hooks.Responder {
	return hooks.NewResponder(mergeFollowUpMessages, nil, encodeFollowUpMessage)
}

func mergeFollowUpMessages(acc, out *Output) *Output {
	return &Output{followUpMessage: common.JoinReasons(acc.followUpMessage, out.followUpMessage)}
}

func encodeFollowUpMessage(o *Output) ([]byte, int, error) {
	return common.EncodeStringField("followup_message", o.followUpMessage)
}
