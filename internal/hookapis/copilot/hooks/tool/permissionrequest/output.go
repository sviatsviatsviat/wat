package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PermissionRequest events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithInterrupt stops the session when true.
	WithInterrupt(v bool) Output
}

type output struct {
	common.ResponseState[output, permissionRequestFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.behavior == "" && o.Fields.message == "" && !o.Fields.interrupt
}

// WithInterrupt stops the session when true.
func (o output) WithInterrupt(v bool) Output {
	o.Fields.interrupt = v
	return o
}

// Stop reports whether remaining handlers should be skipped.
// Hard Deny stops; SoftDeny (suppressWarnExit) does not.
func (o output) Stop() bool {
	return o.Fields.behavior == behaviorDeny && !o.Fields.suppressWarnExit
}
