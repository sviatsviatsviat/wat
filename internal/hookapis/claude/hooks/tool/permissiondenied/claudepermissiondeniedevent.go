package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudePermissionDeniedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePermissionDeniedEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}
