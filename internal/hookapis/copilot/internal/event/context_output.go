package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ContextOutput is an additional_context-only response for Copilot events that
// only accept that field. Construct via ContextResult.
type ContextOutput interface {
	common.Output
	isContextOutput()
}

type contextOutput struct {
	common.ResponseState[contextOutput, contextOutputFields]
}

type contextOutputFields struct {
	additionalContext string
}

func (f contextOutputFields) response() contextOutput {
	return contextOutput{common.ResponseState[contextOutput, contextOutputFields]{Fields: f}}
}

func (contextOutput) isContextOutput() {}

// ContextResult returns a ContextOutput with optional additional context.
func ContextResult(text string) ContextOutput {
	return contextOutputFields{additionalContext: text}.response()
}

// IsZero reports whether this hook response is empty.
func (o contextOutput) IsZero() bool {
	return o.Fields.additionalContext == ""
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f contextOutputFields) EncodeFields() ([]byte, int, error) {
	return EncodeAdditionalContext(f.additionalContext)
}

// MergeFields folds the response fields for this event.
func (f contextOutputFields) MergeFields(b contextOutputFields) (common.Output, []string, error) {
	return contextOutputFields{
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), nil, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o contextOutput) Stop() bool {
	return false
}
