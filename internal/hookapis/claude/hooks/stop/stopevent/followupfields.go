package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// followUpFields blocks the stop of the event named eventName with reason.
type followUpFields struct {
	eventName string
	reason    string
}

func (f followUpFields) response() output {
	return output{common.ResponseState[output, followUpFields]{Fields: f}}
}

// EncodeFields renders this output as Claude Code stdout JSON.
func (f followUpFields) EncodeFields() ([]byte, int, error) {
	return event.MarshalHookOutput(f.eventName, func(top, _ map[string]any) {
		top["decision"] = "block"
		if f.reason != "" {
			top["reason"] = f.reason
		}
	})
}

// MergeFields joins the reasons.
func (f followUpFields) MergeFields(b followUpFields) (common.Output, []string, error) {
	return followUpFields{eventName: f.eventName, reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
