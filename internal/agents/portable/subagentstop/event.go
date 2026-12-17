package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Event is the normalized view of a subagent finishing a turn.
type Event struct {
	stop.Event
}

// Target returns the portable target of Event, which no agent sends.
func Target() hooks.Target {
	return hooks.Target{Agent: model.Dialect, Event: "SubagentStop"}
}
