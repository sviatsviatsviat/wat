package userpromptexpansion

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudeUserPromptExpansionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeUserPromptExpansionEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
