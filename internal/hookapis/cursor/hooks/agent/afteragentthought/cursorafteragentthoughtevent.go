package afteragentthought

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorAfterAgentThoughtEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterAgentThoughtEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
