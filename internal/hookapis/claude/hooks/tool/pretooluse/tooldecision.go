package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type toolDecision struct {
	decision     event.PermissionDecision
	reason       string
	updatedInput map[string]any
}

func (f toolDecision) response() output {
	return output{common.ResponseState[output, toolDecision]{Fields: f}}
}

func (f toolDecision) encodeInto(_, hso map[string]any) {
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
}

// EncodeFields renders this output as Claude Code stdout JSON.
func (f toolDecision) EncodeFields() ([]byte, int, error) {
	return event.MarshalHookOutput(hookEventName, f.encodeInto)
}

// MergeFields folds the response fields for this event.
func (f toolDecision) MergeFields(b toolDecision) (common.Output, []string, error) {
	decision, reason := common.MergeRankedString(
		string(f.decision), f.reason,
		string(b.decision), b.reason,
		common.PermissionRankString,
	)
	updatedInput, w := common.TakeLastMap("updatedInput", f.updatedInput, b.updatedInput)
	return toolDecision{
		decision:     event.PermissionDecision(decision),
		reason:       reason,
		updatedInput: updatedInput,
	}.response(), common.Warnings(w), nil
}
