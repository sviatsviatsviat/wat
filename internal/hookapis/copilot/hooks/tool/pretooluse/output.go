package pretooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Output is the response for PreToolUse events.
// Construct via Ask. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, toolPermissionFields]
}

func (output) isOutput() {}

func (output) IsZero() bool { return false }

func (output) Stop() bool { return false }
