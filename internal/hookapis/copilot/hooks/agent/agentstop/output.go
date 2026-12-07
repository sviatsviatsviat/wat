package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for AgentStop events.
// Construct via the builders in this package. A nil value is a no-op.
// SubagentStop uses its own Output type, which also supports modifiedResponse.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, agentStopFields]
}

type agentStopFields struct {
	reason string
}

func (f agentStopFields) response() output {
	return output{common.ResponseState[output, agentStopFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.reason == ""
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

// Stop reports whether remaining handlers should be skipped. It is always
// false: a FollowUp keeps the agent working rather than denying an action, so
// every handler runs and their reasons are joined in hook order.
func (o output) Stop() bool {
	return false
}
