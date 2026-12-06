package afteragentresponse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "afterAgentResponse"

// Event is the afterAgentResponse hook event. It is observe-only: Cursor does
// not currently support output fields for this hook.
//
// Cursor's hooks.json matcher for afterAgentResponse is the fixed value
// AgentResponse. That filter is host configuration, not a field on this
// payload.
type Event struct {
	hookkit.EventMetadata[cursorAfterAgentResponseEvent] `json:"-"`
	event.Envelope
	// Text is the assistant's final response text.
	Text string `json:"text"`
}

// Target returns the Cursor afterAgentResponse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorAfterAgentResponseEvent{}.Target() }

type cursorAfterAgentResponseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterAgentResponseEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
