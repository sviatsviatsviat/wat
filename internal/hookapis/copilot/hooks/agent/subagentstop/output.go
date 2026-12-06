package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for SubagentStop events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
//
// Copilot host rules for this event:
//   - decision "block" with reason forces another subagent turn;
//   - modifiedResponse replaces the text returned to the parent when the
//     subagent is allowed to complete;
//   - a valid block wins over modifiedResponse (rewrite is discarded);
//   - rewrites do not compose: every handler sees the original response text,
//     and the last non-empty modifiedResponse wins.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedResponse replaces the response returned to the parent when
	// the subagent is allowed to complete.
	WithModifiedResponse(text string) Output
}

type output struct {
	common.ResponseState[output, subagentStopFields]
}

type subagentStopFields struct {
	reason           string
	modifiedResponse string
}

func (f subagentStopFields) response() output {
	return output{common.ResponseState[output, subagentStopFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.reason == "" && o.Fields.modifiedResponse == ""
}

// WithModifiedResponse replaces the response returned to the parent when the
// subagent is allowed to complete.
func (o output) WithModifiedResponse(text string) Output {
	o.Fields.modifiedResponse = text
	return o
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
	reason, warnReason := common.TakeLastString("reason", f.reason, b.reason)
	modified, warnMod := common.TakeLastString("modifiedResponse", f.modifiedResponse, b.modifiedResponse)
	var warnings []string
	if warnReason != "" {
		warnings = append(warnings, warnReason)
	}
	if warnMod != "" {
		warnings = append(warnings, warnMod)
	}
	return subagentStopFields{reason: reason, modifiedResponse: modified}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
// A FollowUp (block) stops the chain; a response rewrite alone does not, so
// later handlers can still supply the winning modifiedResponse.
func (o output) Stop() bool {
	return o.Fields.reason != ""
}
