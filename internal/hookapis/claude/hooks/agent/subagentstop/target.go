package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Target is the target of the SubagentStop hook event.
func Target() common.Target {
	return runtime.Codec.Target(hookEventName)
}
