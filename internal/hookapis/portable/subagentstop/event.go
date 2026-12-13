package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Event is the normalized view of a subagent finishing a turn.
type Event struct {
	stop.Event
}

// Target returns the portable target of the event, which no agent sends.
func (Event) Target() common.Target {
	return common.Target{Agent: model.Dialect, Event: "SubagentStop"}
}
