package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Output is the response for PreToolUse events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedArgs replaces tool arguments when set.
	WithModifiedArgs(args map[string]any) Output
}

type output struct {
	common.ResponseState[output, toolPermissionFields]
}

type toolPermissionFields struct {
	decision     event.PermissionDecision
	reason       string
	modifiedArgs map[string]any
}

func (f toolPermissionFields) response() output {
	return output{common.ResponseState[output, toolPermissionFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.reason == "" && o.Fields.modifiedArgs == nil
}

// WithModifiedArgs replaces tool arguments when set.
func (o output) WithModifiedArgs(args map[string]any) Output {
	o.Fields.modifiedArgs = args
	return o
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f toolPermissionFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.decision != "" {
		out["permission_decision"] = string(f.decision)
		if f.reason != "" {
			out["permission_decision_reason"] = f.reason
		}
	}
	if f.modifiedArgs != nil {
		out["modified_args"] = f.modifiedArgs
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f toolPermissionFields) MergeFields(b toolPermissionFields) (common.Output, []string, error) {
	decision, reason := common.MergeRankedString(
		string(f.decision), f.reason,
		string(b.decision), b.reason,
		common.PermissionRankString,
	)
	modifiedArgs, warn := common.TakeLastMap("modified_args", f.modifiedArgs, b.modifiedArgs)
	var warnings []string
	if warn != "" {
		warnings = append(warnings, warn)
	}
	return toolPermissionFields{
		decision:     event.PermissionDecision(decision),
		reason:       reason,
		modifiedArgs: modifiedArgs,
	}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Fields.decision == event.DecisionDeny
}
