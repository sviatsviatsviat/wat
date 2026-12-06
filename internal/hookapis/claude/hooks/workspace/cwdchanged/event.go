package cwdchanged

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "CwdChanged"

// Event is the CwdChanged hook event.
type Event struct {
	common.EventMetadata[claudeCwdChangedEvent] `json:"-"`
	event.Envelope
	// NewCwd is the new working directory.
	NewCwd string `json:"new_cwd"`
	// OldCwd is the previous working directory.
	OldCwd string `json:"old_cwd,omitempty"`
}

// Target returns the Claude Code CwdChanged hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeCwdChangedEvent{}.Target() }

type claudeCwdChangedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeCwdChangedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
