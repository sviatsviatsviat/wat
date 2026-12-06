package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the subagentStart hook event.
type Event struct {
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

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.SubagentStart }

// Target returns the Cursor subagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.SubagentStart, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.SubagentStart, Target().Decode)
}
