package beforesubmitprompt

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for beforeSubmitPrompt events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
// Blocking is expressed as continue:false (optionally with user_message) and
// process exit 0; Cursor does not use exit 2 as the control channel for this event.
type Output interface {
	common.Output
	isOutput()
	// WithContinue sets whether prompt submission should continue.
	WithContinue(v bool) Output
	// WithUserMessage sets a user-facing message when blocking.
	WithUserMessage(msg string) Output
}

type output struct {
	common.ResponseState[output, promptFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.cont == nil && o.Fields.userMessage == ""
}

// WithContinue sets whether prompt submission should continue.
func (o output) WithContinue(v bool) Output {
	o.Fields.cont = &v
	return o
}

// WithUserMessage sets a user-facing message when blocking.
func (o output) WithUserMessage(msg string) Output {
	o.Fields.userMessage = msg
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Fields.cont != nil && !*o.Fields.cont
}
