package aftershellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

type cursorAfterShellExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterShellExecutionEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, decode)
}
