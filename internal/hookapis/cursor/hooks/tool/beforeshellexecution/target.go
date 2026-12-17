package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
)

// Target is the target of the beforeShellExecution hook event.
func Target() hooks.Target {
	return hooks.Target{Agent: event.Dialect, Event: hookEventName}
}
