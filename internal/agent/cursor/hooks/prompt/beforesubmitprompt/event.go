package beforesubmitprompt

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "beforeSubmitPrompt"

// Event is the beforeSubmitPrompt hook event. Cursor calls it after the user
// hits send and before the backend request. In hooks.json, matchers for this
// event are matched against the value UserPromptSubmit (a config filter string,
// not the wire hook_event_name).
type Event struct {
	hookkit.EventMetadata[cursorBeforeSubmitPromptEvent] `json:"-"`
	event.Envelope
	// Prompt is the user prompt about to be submitted.
	Prompt string `json:"prompt"`
	// Attachments are context attachments associated with the prompt.
	Attachments []event.Attachment `json:"attachments"`
}

// Target returns the Cursor beforeSubmitPrompt hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorBeforeSubmitPromptEvent{}.Target() }

type cursorBeforeSubmitPromptEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeSubmitPromptEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
