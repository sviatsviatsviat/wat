package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorPostToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPostToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}
