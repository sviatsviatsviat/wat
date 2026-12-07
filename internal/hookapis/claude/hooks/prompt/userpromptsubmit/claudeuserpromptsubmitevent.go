package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudeUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeUserPromptSubmitEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
