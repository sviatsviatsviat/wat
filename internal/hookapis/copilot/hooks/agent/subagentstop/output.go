package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the SubagentStop response; nil is a no-op. A block wins over
// modifiedResponse; handlers see the original text, and the last rewrite wins.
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
