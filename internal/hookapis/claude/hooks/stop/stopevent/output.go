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

func (output) IsZero() bool { return false }

func (output) Stop() bool {
	// A block keeps the agent working, so the other hooks still run.
	return false
}
