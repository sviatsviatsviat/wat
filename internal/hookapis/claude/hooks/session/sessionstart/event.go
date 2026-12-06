package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "SessionStart"

// Event is the SessionStart hook event.
type Event struct {
	common.EventMetadata[claudeSessionStartEvent] `json:"-"`
	event.Envelope
	// Source is the session start source (startup, resume, clear, compact).
	Source string `json:"source"`
	// Model is the model name when provided.
	Model string `json:"model,omitempty"`
	// SessionTitle is the session title when provided.
	SessionTitle string `json:"session_title,omitempty"`
}

// Target returns the Claude Code SessionStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeSessionStartEvent{}.Target() }

type claudeSessionStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSessionStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
