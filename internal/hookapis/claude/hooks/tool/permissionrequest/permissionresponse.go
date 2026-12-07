package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type permissionResponse struct {
	behavior           string
	updatedInput       map[string]any
	updatedPermissions []event.PermissionUpdate
	message            string
	interrupt          bool
	additionalContext  string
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
