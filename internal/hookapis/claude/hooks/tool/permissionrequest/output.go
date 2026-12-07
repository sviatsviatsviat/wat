package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	// WithUpdatedInput replaces tool arguments when set.
	WithUpdatedInput(input map[string]any) Output
	// WithUpdatedPermissions applies permission update entries on allow.
	// Entries match the permission_suggestions shape; a common pattern is to
	// echo a suggestion from the event. The slice is cloned.
	WithUpdatedPermissions(updates []event.PermissionUpdate) Output
	// WithInterrupt stops the session when true.
	WithInterrupt(v bool) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	event.CommonSetters[permissionResponse, Output]
}

type output struct {
	event.CommonState[output, permissionResponse, Output]
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.behavior == "" && o.Fields.updatedInput == nil &&
		o.Fields.updatedPermissions == nil && o.Fields.message == "" && !o.Fields.interrupt &&
		o.Fields.additionalContext == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Common.Stop() || o.Fields.behavior == "deny"
}

// WithUpdatedInput replaces tool arguments when set.
func (o output) WithUpdatedInput(input map[string]any) Output {
	o.Fields.updatedInput = input
	return o
}

// WithUpdatedPermissions applies permission update entries on allow.
func (o output) WithUpdatedPermissions(updates []event.PermissionUpdate) Output {
	o.Fields.updatedPermissions = event.ClonePermissionUpdates(updates)
	return o
}

// WithInterrupt stops the session when true.
func (o output) WithInterrupt(v bool) Output {
	o.Fields.interrupt = v
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

func takeLastPermissionUpdates(dst, src []event.PermissionUpdate) ([]event.PermissionUpdate, string) {
	if src == nil {
		return dst, ""
	}
	cloned := event.ClonePermissionUpdates(src)
	if dst != nil {
		return cloned, common.OverwriteWarning("updatedPermissions")
	}
	return cloned, ""
}
