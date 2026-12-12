package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type subagentStopFields struct {
	reason string
}

func (f subagentStopFields) response() *Output {
	return &Output{common.ResponseState[*Output, subagentStopFields]{Fields: f}}
}

func (f subagentStopFields) EncodeFields() ([]byte, int, error) {
	// The Copilot Hooks reference uses these names for both camelCase and VS
	// Code compatible configs.
	if f.reason != "" {
		out := map[string]any{
			"decision": "block",
			"reason":   f.reason,
		}
		return common.EncodeJSON(out, 0)
	}
	return nil, 0, nil
}

func (f subagentStopFields) MergeFields(b subagentStopFields) (common.Output, []string, error) {
	return subagentStopFields{reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
