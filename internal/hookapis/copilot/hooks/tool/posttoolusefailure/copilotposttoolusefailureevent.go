package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

type copilotPostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPostToolUseFailureEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}
