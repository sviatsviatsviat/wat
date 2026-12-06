package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "WorktreeCreate"

// Event is the WorktreeCreate hook event.
type Event struct {
	common.EventMetadata[claudeWorktreeCreateEvent] `json:"-"`
	event.Envelope
	// Name is the slug identifier for the new worktree.
	Name string `json:"name"`
}

// Target returns the Claude Code WorktreeCreate hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeWorktreeCreateEvent{}.Target() }

type claudeWorktreeCreateEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeCreateEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
