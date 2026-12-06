package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "SubagentStop"

// Event is the SubagentStop hook event.
type Event struct {
	hookkit.EventMetadata[claudeSubagentStopEvent] `json:"-"`
	event.Envelope
	event.StopActiveFields
	// AgentTranscriptPath is the subagent transcript path when provided.
	AgentTranscriptPath string `json:"agent_transcript_path,omitempty"`
}

// Target returns the Claude Code SubagentStop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeSubagentStopEvent{}.Target() }

type claudeSubagentStopEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSubagentStopEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
