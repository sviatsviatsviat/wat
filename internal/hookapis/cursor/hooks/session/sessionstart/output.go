package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for sessionStart events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
//
// Meaningful fields are env and additional_context. Cursor's schema also
// accepts continue and user_message, but the host does not enforce them for
// sessionStart, so this SDK does not expose builders for those fields.
type Output interface {
	common.Output
	isOutput()
	// WithEnv sets environment variables for the session.
	WithEnv(env map[string]string) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
}

type output struct {
	common.ResponseState[output, sessionStartFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return len(o.Fields.env) == 0 && o.Fields.additionalContext == ""
}

// WithEnv sets environment variables for the session.
func (o output) WithEnv(env map[string]string) Output {
	o.Fields.env = env
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}
