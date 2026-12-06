package afteragentthought

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "afterAgentThought"

// Event is the afterAgentThought hook event. It is observe-only: Cursor does
// not currently support output fields for this hook.
//
// Cursor's hooks.json matcher for afterAgentThought is the fixed value
// AgentThought. That filter is host configuration, not a field on this
// payload.
type Event struct {
	common.EventMetadata[cursorAfterAgentThoughtEvent] `json:"-"`
	event.Envelope
	// Text is the fully aggregated thinking text for the completed block.
	Text string `json:"text"`
	// DurationMs is the thinking-block duration in milliseconds when present.
	DurationMs int64 `json:"duration_ms"`
}

// Target returns the Cursor afterAgentThought hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorAfterAgentThoughtEvent{}.Target() }

type cursorAfterAgentThoughtEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterAgentThoughtEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
