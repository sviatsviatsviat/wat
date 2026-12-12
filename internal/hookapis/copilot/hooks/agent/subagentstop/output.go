package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for SubagentStop events; nil is a no-op.
//
// Copilot host rules for this event:
//   - decision "block" with reason forces another subagent turn;
//   - modifiedResponse replaces the text returned to the parent;
//   - a valid block wins over modifiedResponse;
//   - rewrites do not compose: every handler sees the original text, and
//     the last non-empty one wins.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, subagentStopFields]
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
