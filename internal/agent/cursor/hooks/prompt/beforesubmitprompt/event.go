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
	event.Envelope
	// Prompt is the user prompt about to be submitted.
	Prompt string `json:"prompt"`
	// Attachments are context attachments associated with the prompt.
	Attachments []event.Attachment `json:"attachments"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return hookEventName }

// Target returns the Cursor beforeSubmitPrompt hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: hookEventName, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }
