package setup

import (
	"maps"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for Setup events.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
	WithEnv(env map[string]string) Output
	event.CommonSetters[setupFields, Output]
}

type output struct {
	event.CommonState[output, setupFields, Output]
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.additionalContext == "" && len(o.Fields.env) == 0
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
// The map is cloned so later caller mutations do not change the encoded payload.
func (o output) WithEnv(env map[string]string) Output {
	o.Fields.env = maps.Clone(env)
	return o
}
