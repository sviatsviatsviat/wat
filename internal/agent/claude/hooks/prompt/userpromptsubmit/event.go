package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "UserPromptSubmit"

// Event is the UserPromptSubmit hook event.
type Event struct {
	hookkit.EventMetadata[claudeUserPromptSubmitEvent] `json:"-"`
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

// Target returns the Claude Code UserPromptSubmit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeUserPromptSubmitEvent{}.Target() }

type claudeUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeUserPromptSubmitEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
