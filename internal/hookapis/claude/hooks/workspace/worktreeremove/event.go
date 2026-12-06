package worktreeremove

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "WorktreeRemove"

// Event is the WorktreeRemove hook event.
type Event struct {
	common.EventMetadata[claudeWorktreeRemoveEvent] `json:"-"`
	event.Envelope
	// WorktreePath is the worktree path being removed.
	WorktreePath string `json:"worktree_path"`
}

// Target returns the Claude Code WorktreeRemove hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeWorktreeRemoveEvent{}.Target() }

type claudeWorktreeRemoveEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeWorktreeRemoveEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
