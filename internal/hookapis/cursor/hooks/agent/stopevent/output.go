package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the stop and subagentStop response; nil is a no-op. A follow-up
// exits 0 and becomes the next user message.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, stopFields]
}

func (output) isOutput() {}

func (o output) IsZero() bool {
	return o.Fields.followUpMessage == ""
}

func (o output) Stop() bool {
	return false
}
