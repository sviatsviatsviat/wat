package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type subagentStopFields struct {
	reason           string
	modifiedResponse string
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
	if f.modifiedResponse == "" {
		return nil, 0, nil
	}
	out := map[string]any{
		"modifiedResponse": f.modifiedResponse,
	}
	return common.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f subagentStopFields) MergeFields(b subagentStopFields) (common.Output, []string, error) {
	reason := common.JoinReasons(f.reason, b.reason)
	modified, warnMod := common.TakeLastString("modifiedResponse", f.modifiedResponse, b.modifiedResponse)
	var warnings []string
	if warnMod != "" {
		warnings = append(warnings, warnMod)
	}
	return subagentStopFields{reason: reason, modifiedResponse: modified}.response(), warnings, nil
}
