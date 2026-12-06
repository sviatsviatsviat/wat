package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	// WithUpdatedInput replaces tool arguments when set.
	WithUpdatedInput(input map[string]any) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	event.CommonSetters[toolDecision, Output]
}

type output struct {
	event.CommonState[output, toolDecision, Output]
}

type toolDecision struct {
	decision          event.PermissionDecision
	reason            string
	updatedInput      map[string]any
	additionalContext string
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.decision == "" && o.Fields.reason == "" &&
		o.Fields.updatedInput == nil && o.Fields.additionalContext == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Common.Stop() || o.Fields.decision == event.DecisionDeny
}

// WithUpdatedInput replaces tool arguments when set.
func (o output) WithUpdatedInput(input map[string]any) Output {
	o.Fields.updatedInput = input
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

func (f toolDecision) encodeInto(top, hso map[string]any) {
	if f.decision != "" {
		hso["permissionDecision"] = string(f.decision)
		if f.reason != "" {
			hso["permissionDecisionReason"] = f.reason
		}
	} else if f.updatedInput != nil {
		hso["permissionDecision"] = "allow"
	}
	if f.updatedInput != nil {
		hso["updatedInput"] = f.updatedInput
	}
	event.ApplyAdditionalContext(hso, f.additionalContext)
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f toolDecision) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f toolDecision) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f toolDecision) MergeFields(b toolDecision, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	decision, reason := common.MergeRankedString(
		string(f.decision), f.reason,
		string(b.decision), b.reason,
		common.PermissionRankString,
	)
	updatedInput, w := common.TakeLastMap("updatedInput", f.updatedInput, b.updatedInput)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := toolDecision{
		decision:          event.PermissionDecision(decision),
		reason:            reason,
		updatedInput:      updatedInput,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
