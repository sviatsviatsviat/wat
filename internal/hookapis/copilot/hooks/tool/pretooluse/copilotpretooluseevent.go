package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

type copilotPreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPreToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}
