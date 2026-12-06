package cwdchanged

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "CwdChanged"

// Event is the CwdChanged hook event.
type Event struct {
	hookkit.EventMetadata[claudeCwdChangedEvent] `json:"-"`
	event.Envelope
	// NewCwd is the new working directory.
	NewCwd string `json:"new_cwd"`
	// OldCwd is the previous working directory.
	OldCwd string `json:"old_cwd,omitempty"`
}

// Target returns the Claude Code CwdChanged hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeCwdChangedEvent{}.Target() }

type claudeCwdChangedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeCwdChangedEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
