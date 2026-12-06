package teammateidle

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "TeammateIdle"

// Event is the TeammateIdle hook event.
type Event struct {
	hookkit.EventMetadata[claudeTeammateIdleEvent] `json:"-"`
	event.Envelope
	// TeammateName is the idle teammate identity.
	TeammateName string `json:"teammate_name"`
	// TeamName is the agent team name when provided.
	TeamName string `json:"team_name"`
}

// Target returns the Claude Code TeammateIdle hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeTeammateIdleEvent{}.Target() }

type claudeTeammateIdleEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeTeammateIdleEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
