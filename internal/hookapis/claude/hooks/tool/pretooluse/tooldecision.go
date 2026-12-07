package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type toolDecision struct {
	reason string
}

func (f toolDecision) response() output {
	return output{common.ResponseState[output, toolDecision]{Fields: f}}
}

// EncodeFields renders this output as Claude Code stdout JSON.
func (f toolDecision) EncodeFields() ([]byte, int, error) {
	return event.MarshalHookOutput(hookEventName, f.encodeInto)
}

func (f toolDecision) encodeInto(_, hso map[string]any) {
	hso["permissionDecision"] = "ask"
	if f.reason != "" {
		hso["permissionDecisionReason"] = f.reason
	}
}

// MergeFields joins the reasons of two asks in hook order.
func (f toolDecision) MergeFields(b toolDecision) (common.Output, []string, error) {
	return toolDecision{reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
