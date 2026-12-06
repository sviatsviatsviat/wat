package taskcompleted

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

const hookEventName = "TaskCompleted"

// Event is the TaskCompleted hook event.
type Event struct {
	event.Envelope
	event.TaskFields
}

// EventName returns the hook event name.
func (Event) EventName() string { return hookEventName }

// Target returns the Claude Code TaskCompleted hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: hookEventName, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }
