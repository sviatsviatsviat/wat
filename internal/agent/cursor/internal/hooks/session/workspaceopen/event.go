package workspaceopen

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the workspaceOpen hook event.
// Event is an app lifecycle hook: it fires in the Cursor desktop app and CLI
// when a workspace opens or its folders change, and is skipped when there are
// zero workspace folders. Event does not run in cloud agents.
type Event struct {
	event.Envelope
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.WorkspaceOpen }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.WorkspaceOpen, hookkit.EventDecoder[Event](c))
}
