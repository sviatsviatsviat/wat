package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
)

// Target is the target of the beforeReadFile hook event.
func Target() common.Target {
	return common.Target{Agent: event.Dialect, Event: hookEventName}
}
