package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorBeforeReadFileEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeReadFileEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
