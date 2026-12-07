package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudeWorktreeCreateEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeCreateEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
