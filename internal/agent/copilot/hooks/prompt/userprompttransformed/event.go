package userprompttransformed

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "UserPromptTransformed"

// Event is the UserPromptTransformed hook event.
//
// It fires after the runtime transforms a submitted prompt into model-facing
// content, just before that content is emitted and persisted to session
// history. Mutation-only: handlers may rewrite the model-facing content but
// cannot block or handle the turn.
type Event struct {
	hookkit.EventMetadata[copilotUserPromptTransformedEvent] `json:"-"`
	event.Envelope
	// Prompt is the user prompt after UserPromptSubmitted hooks have run.
	Prompt string `json:"prompt"`
	// TransformedPrompt is the runtime-transformed content the model will receive.
	TransformedPrompt string `json:"transformed_prompt"`
}

// Target returns the GitHub Copilot UserPromptTransformed hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotUserPromptTransformedEvent{}.Target() }

type copilotUserPromptTransformedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptTransformedEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
