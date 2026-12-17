package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Target is the target of the Stop hook event.
func Target() common.Target {
	return common.Target{Agent: runtime.Dialect, Event: hookEventName}
}
