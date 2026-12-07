package userprompttransformed

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

type copilotUserPromptTransformedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptTransformedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
