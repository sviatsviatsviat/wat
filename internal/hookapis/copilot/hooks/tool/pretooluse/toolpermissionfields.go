package pretooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type toolPermissionFields struct {
	reason string
}

func (f toolPermissionFields) response() output {
	return output{common.ResponseState[output, toolPermissionFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f toolPermissionFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{"permission_decision": "ask"}
	if f.reason != "" {
		out["permission_decision_reason"] = f.reason
	}
	return common.EncodeObject(out)
}

// MergeFields joins the reasons of two asks in hook order.
func (f toolPermissionFields) MergeFields(b toolPermissionFields) (common.Output, []string, error) {
	return toolPermissionFields{reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
