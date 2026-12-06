package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "UserPromptSubmit"

// Event is the UserPromptSubmit hook event.
type Event struct {
	common.EventMetadata[claudeUserPromptSubmitEvent] `json:"-"`
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

// Target returns the Claude Code UserPromptSubmit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeUserPromptSubmitEvent{}.Target() }

type claudeUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeUserPromptSubmitEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
