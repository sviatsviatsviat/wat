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

type permissionResponse struct {
	behavior           string
	updatedInput       map[string]any
	updatedPermissions []event.PermissionUpdate
	message            string
	interrupt          bool
	additionalContext  string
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

func (f permissionResponse) encodeInto(top, hso map[string]any) {
	if f.behavior != "" {
		dec := map[string]any{"behavior": f.behavior}
		if f.updatedInput != nil {
			dec["updatedInput"] = f.updatedInput
		}
		if f.behavior == "allow" && f.updatedPermissions != nil {
			dec["updatedPermissions"] = f.updatedPermissions
		}
		if f.message != "" {
			dec["message"] = f.message
		}
		if f.interrupt {
			dec["interrupt"] = true
		}
		hso["decision"] = dec
	}
	event.ApplyAdditionalContext(hso, f.additionalContext)
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f permissionResponse) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f permissionResponse) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f permissionResponse) MergeFields(b permissionResponse, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	behavior, message := common.MergeRankedString(
		f.behavior, f.message,
		b.behavior, b.message,
		common.PermissionRankString,
	)
	updatedInput, w := common.TakeLastMap("updatedInput", f.updatedInput, b.updatedInput)
	if w != "" {
		warnings = append(warnings, w)
	}
	updatedPermissions, w := takeLastPermissionUpdates(f.updatedPermissions, b.updatedPermissions)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := permissionResponse{
		behavior:           behavior,
		updatedInput:       updatedInput,
		updatedPermissions: updatedPermissions,
		message:            message,
		interrupt:          f.interrupt || b.interrupt,
		additionalContext:  common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}
	return merged.WithCommon(mergedCommon), warnings, nil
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
