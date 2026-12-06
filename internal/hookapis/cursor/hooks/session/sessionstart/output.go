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

type sessionStartFields struct {
	env               map[string]string
	additionalContext string
}

func (f sessionStartFields) response() output {
	return output{common.ResponseState[output, sessionStartFields]{Fields: f}}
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

// EncodeFields renders this output as Cursor stdout JSON.
func (f sessionStartFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if len(f.env) > 0 {
		out["env"] = f.env
	}
	if f.additionalContext != "" {
		out["additional_context"] = f.additionalContext
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f sessionStartFields) MergeFields(b sessionStartFields) (common.Output, []string, error) {
	var warnings []string
	env, w := common.TakeLastMap("env", f.env, b.env)
	if w != "" {
		warnings = append(warnings, w)
	}
	return sessionStartFields{
		env:               env,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}
