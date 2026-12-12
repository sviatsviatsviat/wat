package pretooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Output is the response for PreToolUse events.
// Construct via Ask. A nil value is a no-op.
type Output struct {
	common.ResponseState[*Output, toolPermissionFields]
}

// IsZero reports false: an ask is always sent.
func (*Output) IsZero() bool { return false }

// Stop reports false: the remaining hooks still run.
func (*Output) Stop() bool { return false }
