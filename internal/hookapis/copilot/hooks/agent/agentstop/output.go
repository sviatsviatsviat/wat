package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for AgentStop events.
// Construct via the builders in this package. A nil value is a no-op.
// SubagentStop uses its own Output type, which also supports modifiedResponse.
type Output struct {
	common.ResponseState[*Output, agentStopFields]
}

// IsZero reports whether o has no reason to send.
func (o *Output) IsZero() bool {
	return o.Fields.reason == ""
}

// Stop reports false: a follow-up keeps the agent working, so the other hooks
// still run and their reasons are joined.
func (o *Output) Stop() bool {
	return false
}
