package workspaceopen

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "workspaceOpen"

// Event is the workspaceOpen hook event.
// Event is an app lifecycle hook: it fires in the Cursor desktop app and CLI
// when a workspace opens or its folders change, and is skipped when there are
// zero workspace folders. Event does not run in cloud agents.
type Event struct {
	common.EventMetadata[cursorWorkspaceOpenEvent] `json:"-"`
	event.Envelope
}

// Target returns the Cursor workspaceOpen hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorWorkspaceOpenEvent{}.Target() }

type cursorWorkspaceOpenEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorWorkspaceOpenEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
