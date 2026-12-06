package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "subagentStart"

// Event is the subagentStart hook event.
type Event struct {
	common.EventMetadata[cursorSubagentStartEvent] `json:"-"`
	event.Envelope
	event.SubagentFields
	// ParentConversationID is the parent conversation identifier.
	ParentConversationID string `json:"parent_conversation_id"`
	// ToolCallID is the tool call identifier that spawned this subagent.
	ToolCallID string `json:"tool_call_id"`
	// SubagentModel is the model the subagent will use. Live Cursor may send
	// automatic-selection sentinels "", "auto", "default", or "inherit"
	// (case-insensitive after trim) in addition to concrete model IDs. Treat
	// those sentinels as unpinned. When Envelope.Model and SubagentModel are
	// the same concrete ID, the Task is pinned; that equality is not inherit.
	SubagentModel string `json:"subagent_model"`
	// IsParallelWorker reports whether the subagent runs as a parallel worker.
	IsParallelWorker bool `json:"is_parallel_worker"`
	// GitBranch is the git branch the subagent runs on, when present.
	GitBranch string `json:"git_branch"`
}

// Target returns the Cursor subagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorSubagentStartEvent{}.Target() }

type cursorSubagentStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorSubagentStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
