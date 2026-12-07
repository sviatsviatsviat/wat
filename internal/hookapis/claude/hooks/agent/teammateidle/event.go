package teammateidle

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "TeammateIdle"

// Event is the TeammateIdle hook event.
type Event struct {
	common.EventMetadata[claudeTeammateIdleEvent] `json:"-"`
	event.Envelope
	// TeammateName is the idle teammate identity.
	TeammateName string `json:"teammate_name"`
	// TeamName is the agent team name when provided.
	TeamName string `json:"team_name"`
}

// Target returns the Claude Code TeammateIdle hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeTeammateIdleEvent{}.Target() }
