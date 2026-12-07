package beforesubmitprompt

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorBeforeSubmitPromptEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeSubmitPromptEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
