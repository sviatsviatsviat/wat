package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorSessionEndEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorSessionEndEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
