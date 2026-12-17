package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Responder joins the reasons of every hook's Output, as no verdict ends the
// run: the remaining hooks still run.
func Responder() hooks.Responder {
	return hooks.NewResponder(mergeAsks, nil, encodeAsk)
}

func mergeAsks(acc, out *Output) *Output {
	return &Output{reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeAsk(o *Output) ([]byte, int, error) {
	return event.MarshalHookOutput(hookEventName, func(_, hso map[string]any) {
		hso["permissionDecision"] = "ask"
		if o.reason != "" {
			hso["permissionDecisionReason"] = o.reason
		}
	})
}
