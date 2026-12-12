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

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.reason == ""
}

// Stop reports whether remaining handlers should be skipped. It is always
// false: a FollowUp keeps the subagent working rather than denying an action,
// so every handler runs and their reasons are joined in hook order, and a
// follow-up does not end the chain either.
func (o output) Stop() bool {
	return false
}
