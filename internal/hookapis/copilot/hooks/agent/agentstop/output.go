package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for AgentStop events.
// Construct via the builders in this package. A nil value is a no-op.
// SubagentStop uses its own Output type, which also supports modifiedResponse.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, agentStopFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.reason == ""
}

// Stop reports whether remaining handlers should be skipped. It is always
// false: a FollowUp keeps the agent working rather than denying an action, so
// every handler runs and their reasons are joined in hook order.
func (o output) Stop() bool {
	return false
}
