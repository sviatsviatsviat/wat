package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ContextOutput is an additional_context-only response for Copilot events that
// only accept that field. Construct via ContextResult.
type ContextOutput interface {
	common.Output
	isContextOutput()
}

// ContextResult returns a ContextOutput with optional additional context.
func ContextResult(text string) ContextOutput {
	return contextOutputFields{additionalContext: text}.response()
}

type contextOutput struct {
	common.ResponseState[contextOutput, contextOutputFields]
}

func (contextOutput) isContextOutput() {}

// IsZero reports whether this hook response is empty.
func (o contextOutput) IsZero() bool {
	return o.Fields.additionalContext == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o contextOutput) Stop() bool {
	return false
}
