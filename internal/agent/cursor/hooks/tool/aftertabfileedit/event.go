package aftertabfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the afterTabFileEdit hook event.
type Event struct {
	event.Envelope
	// FilePath is the edited file path.
	FilePath string `json:"file_path"`
	// Edits are the applied Tab edits, including range and line context.
	Edits []event.TabEdit `json:"edits"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.AfterTabFileEdit }

// Target returns the Cursor afterTabFileEdit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.AfterTabFileEdit, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.AfterTabFileEdit, Target().Decode)
}
