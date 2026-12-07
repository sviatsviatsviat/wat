package userpromptsubmitted

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

type copilotUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptSubmitEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
