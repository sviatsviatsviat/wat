package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type subagentStopFields struct {
	reason string
}

func (f subagentStopFields) response() output {
	return output{common.ResponseState[output, subagentStopFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
// Field names decision, reason, and modifiedResponse match the Copilot Hooks
// reference for both camelCase and VS Code compatible configs.
func (f subagentStopFields) EncodeFields() ([]byte, int, error) {
	if f.reason != "" {
		out := map[string]any{
			"decision": "block",
			"reason":   f.reason,
		}
		return common.EncodeJSON(out, 0)
	}
	return nil, 0, nil
}

// MergeFields folds the response fields for this event.
func (f subagentStopFields) MergeFields(b subagentStopFields) (common.Output, []string, error) {
	return subagentStopFields{reason: common.JoinReasons(f.reason, b.reason)}.response(), nil, nil
}
