package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the stop and subagentStop response; nil is a no-op. A follow-up
// exits 0 and becomes the next user message.
type Output struct {
	common.ResponseState[*Output, stopFields]
}

// IsZero reports whether o has no follow-up message.
func (o *Output) IsZero() bool {
	return o.Fields.followUpMessage == ""
}

// Stop reports false: a follow-up keeps the agent working, so the other hooks
// still run and their reasons are joined.
func (o *Output) Stop() bool {
	return false
}
