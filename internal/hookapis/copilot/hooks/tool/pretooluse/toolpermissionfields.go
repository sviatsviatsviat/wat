package pretooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type toolPermissionFields struct {
	reason string
}

func (f toolPermissionFields) response() *Output {
	return &Output{common.ResponseState[*Output, toolPermissionFields]{Fields: f}}
}

func (f toolPermissionFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{"permission_decision": "ask"}
	if f.reason != "" {
		out["permission_decision_reason"] = f.reason
	}
	return common.EncodeObject(out)
}

func (f toolPermissionFields) MergeFields(b toolPermissionFields) (common.Output, []string, error) {
	return toolPermissionFields{reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
