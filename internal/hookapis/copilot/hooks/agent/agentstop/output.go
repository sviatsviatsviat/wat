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

func (o output) IsZero() bool {
	return o.Fields.reason == ""
}

func (o output) Stop() bool {
	// A follow-up keeps the agent working, so the other hooks still run and
	// their reasons are joined.
	return false
}
