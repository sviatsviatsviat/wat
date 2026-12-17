package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Event is the normalized view of a subagent finishing a turn.
type Event struct {
	stop.Event
}

// Target returns the portable target of Event, which no agent sends.
func Target() hooks.Target {
	return hooks.Target{Agent: model.Dialect, Event: "SubagentStop"}
}
