package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// PermissionOutput is the response for permission-gating events.
// Construct via the permission builders. A nil value is a no-op.
type PermissionOutput struct {
	common.ResponseState[*PermissionOutput, permissionOutputFields]
}

// Stop reports true for a denial, which skips the remaining hooks.
func (o *PermissionOutput) Stop() bool {
	return o.Fields.decision == decisionDeny
}
