package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/runtime"
)

// Target is the target of the preToolUse hook event.
func Target() common.Target {
	return common.Target{Agent: runtime.Dialect, Event: hookEventName}
}
