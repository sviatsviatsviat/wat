package userprompttransformed

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "UserPromptTransformed"

// Event is the UserPromptTransformed hook event.
//
// It fires after the runtime transforms a submitted prompt into model-facing
// content, just before that content is emitted and persisted to session
// history. Mutation-only: handlers may rewrite the model-facing content but
// cannot block or handle the turn.
type Event struct {
	common.EventMetadata[copilotUserPromptTransformedEvent] `json:"-"`
	event.Envelope
	// Prompt is the user prompt after UserPromptSubmitted hooks have run.
	Prompt string `json:"prompt"`
	// TransformedPrompt is the runtime-transformed content the model will receive.
	TransformedPrompt string `json:"transformed_prompt"`
}

// Target returns the GitHub Copilot UserPromptTransformed hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotUserPromptTransformedEvent{}.Target() }

type copilotUserPromptTransformedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptTransformedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
