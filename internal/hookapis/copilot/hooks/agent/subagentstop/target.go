package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/runtime"
)

// Target is the target of the SubagentStop hook event.
func Target() common.Target {
	return runtime.Codec.Target(hookEventName)
}
