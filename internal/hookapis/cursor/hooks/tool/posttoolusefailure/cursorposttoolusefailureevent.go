package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorPostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPostToolUseFailureEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}
