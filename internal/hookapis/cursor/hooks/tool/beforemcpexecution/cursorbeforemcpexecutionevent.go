package beforemcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorBeforeMCPExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeMCPExecutionEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}
