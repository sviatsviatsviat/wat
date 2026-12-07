package agentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type agentStopFields struct {
	reason string
}

func (f agentStopFields) response() output {
	return output{common.ResponseState[output, agentStopFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f agentStopFields) EncodeFields() ([]byte, int, error) {
	if f.reason == "" {
		return nil, 0, nil
	}
	out := map[string]any{
		"decision": "block",
		"reason":   f.reason,
	}
	return common.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f agentStopFields) MergeFields(b agentStopFields) (common.Output, []string, error) {
	reason := common.JoinReasons(f.reason, b.reason)
	return agentStopFields{reason: reason}.response(), nil, nil
}
