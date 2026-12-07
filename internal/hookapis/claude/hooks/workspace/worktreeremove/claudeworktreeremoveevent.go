package worktreeremove

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudeWorktreeRemoveEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeRemoveEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
