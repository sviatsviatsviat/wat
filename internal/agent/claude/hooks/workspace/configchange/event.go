package configchange

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the ConfigChange hook event.
type Event struct {
	event.Envelope
	// Source is the config source that changed.
	Source string `json:"source"`
	// FilePath is the path of the changed configuration file when provided.
	FilePath string `json:"file_path"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.ConfigChange }

// Target returns the Claude Code ConfigChange hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.ConfigChange, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.ConfigChange, Target().Decode)
}
