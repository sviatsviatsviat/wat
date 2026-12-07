package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for Stop and SubagentStop events.
// Construct via the builders in this package. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, followUpFields]
}

func (output) isOutput() {}

// IsZero is false: a follow-up always blocks the stop.
func (output) IsZero() bool { return false }

// Stop is false: the block keeps the agent working, so it does not end the hook
// chain.
func (output) Stop() bool { return false }
