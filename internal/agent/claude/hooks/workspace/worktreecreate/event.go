package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the WorktreeCreate hook event.
type Event struct {
	event.Envelope
	// Name is the slug identifier for the new worktree.
	Name string `json:"name"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.WorktreeCreate }

// Target returns the Claude Code WorktreeCreate hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.WorktreeCreate, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.WorktreeCreate, Target().Decode)
}
