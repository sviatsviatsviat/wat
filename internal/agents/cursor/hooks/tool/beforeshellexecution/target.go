package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Target is the target of the beforeShellExecution hook event.
func Target() hooks.Target {
	return hooks.Target{Agent: event.Dialect, Event: hookEventName}
}
