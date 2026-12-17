package stop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of the main agent finishing a turn. Not every
// agent supplies every detail, so nil-check Turn and Subagent.
type Event struct {
	model.Envelope
	Turn     *model.TurnEnd
	Subagent *model.Subagent
}

// FromTurn builds the Stop event of the main agent finishing a turn, with the
// turn details the agent reports and no subagent.
func FromTurn(env model.Envelope, turn model.TurnEnd) *Event {
	return &Event{Envelope: env, Turn: &turn}
}

// Target returns the portable target of the event, which no agent sends.
func (Event) Target() common.Target {
	return common.Target{Agent: model.Dialect, Event: "Stop"}
}
