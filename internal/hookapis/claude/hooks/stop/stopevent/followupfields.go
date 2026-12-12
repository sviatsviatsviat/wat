package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type followUpFields struct {
	eventName string
	reason    string
}

func (f followUpFields) response() *Output {
	return &Output{common.ResponseState[*Output, followUpFields]{Fields: f}}
}

func (f followUpFields) EncodeFields() ([]byte, int, error) {
	return event.MarshalHookOutput(f.eventName, func(top, _ map[string]any) {
		top["decision"] = "block"
		if f.reason != "" {
			top["reason"] = f.reason
		}
	})
}

func (f followUpFields) MergeFields(b followUpFields) (common.Output, []string, error) {
	return followUpFields{eventName: f.eventName, reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
