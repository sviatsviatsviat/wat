package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorPreToolUseEvent struct{}

func (cursorPreToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}
