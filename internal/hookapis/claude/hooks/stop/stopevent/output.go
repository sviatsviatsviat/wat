package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for Stop and SubagentStop events.
// Construct via the builders in this package. A nil value is a no-op.
type Output struct {
	common.ResponseState[*Output, followUpFields]
}

// IsZero reports false: a block is always sent.
func (*Output) IsZero() bool { return false }

// Stop reports false: a block keeps the agent working, so the other hooks still
// run.
func (*Output) Stop() bool {
	return false
}
