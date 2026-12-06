package worktreeremove

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "WorktreeRemove"

// Event is the WorktreeRemove hook event.
type Event struct {
	hookkit.EventMetadata[claudeWorktreeRemoveEvent] `json:"-"`
	event.Envelope
	// WorktreePath is the worktree path being removed.
	WorktreePath string `json:"worktree_path"`
}

// Target returns the Claude Code WorktreeRemove hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeWorktreeRemoveEvent{}.Target() }

type claudeWorktreeRemoveEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeRemoveEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
