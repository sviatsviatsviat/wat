package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/event"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Target is the target of the SubagentStop hook event.
func Target() hooks.Target {
	return hooks.Target{Agent: event.Dialect, Event: hookEventName}
}
