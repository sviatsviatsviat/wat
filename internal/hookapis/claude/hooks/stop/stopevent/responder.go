package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Responder joins the reasons of every hook's Output, as a block keeps the
// agent working: the remaining hooks still run. It serves Stop and
// SubagentStop.
func Responder() hooks.Responder {
	return hooks.NewResponder(mergeFollowUps, nil, encodeFollowUp)
}

func mergeFollowUps(acc, out *Output) *Output {
	return &Output{eventName: acc.eventName, reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeFollowUp(o *Output) ([]byte, int, error) {
	return event.MarshalHookOutput(o.eventName, func(top, _ map[string]any) {
		top["decision"] = "block"
		if o.reason != "" {
			top["reason"] = o.reason
		}
	})
}
