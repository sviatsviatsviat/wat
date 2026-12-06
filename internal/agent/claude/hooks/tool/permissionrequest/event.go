package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PermissionRequest hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	// PermissionSuggestions are optional "always allow" options from the
	// permission dialog. Echo one or more as updatedPermissions on allow to
	// apply them without prompting the user.
	PermissionSuggestions []event.PermissionUpdate `json:"permission_suggestions,omitempty"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.PermissionRequest }

// Target returns the Claude Code PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PermissionRequest, Decode: decode}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEventErr(runtime.Codec, raw, func(e *Event, raw []byte) error {
		return e.BindToolInput(raw)
	})
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.PermissionRequest, decode)
}
