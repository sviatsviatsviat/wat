package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "WorktreeCreate"

// Event is the WorktreeCreate hook event.
type Event struct {
	hookkit.EventMetadata[claudeWorktreeCreateEvent] `json:"-"`
	event.Envelope
	// Name is the slug identifier for the new worktree.
	Name string `json:"name"`
}

// Target returns the Claude Code WorktreeCreate hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeWorktreeCreateEvent{}.Target() }

type claudeWorktreeCreateEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeCreateEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
