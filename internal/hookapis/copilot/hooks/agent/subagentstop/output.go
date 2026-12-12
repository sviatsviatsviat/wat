package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the SubagentStop response; nil is a no-op. A block wins over
// modifiedResponse; handlers see the original text, and the last rewrite wins.
type Output struct {
	common.ResponseState[*Output, subagentStopFields]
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
