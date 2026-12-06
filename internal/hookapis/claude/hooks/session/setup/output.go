package setup

import (
	"maps"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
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

type setupFields struct {
	additionalContext string
	env               map[string]string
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

func (f setupFields) encodeInto(top, hso map[string]any) {
	event.ApplyAdditionalContext(hso, f.additionalContext)
}

// EncodeCommon renders this output as Claude Code stdout JSON.
// WithEnv appends export lines to CLAUDE_ENV_FILE when that env var is set.
func (f setupFields) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalEnvOutput(hookEventName, common, f.encodeInto, f.env, runtime.WriteSessionEnv)
}

// WithCommon rebuilds the response with replacement common fields.
func (f setupFields) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f setupFields) MergeFields(b setupFields, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	env, w := common.TakeLastMap("env", f.env, b.env)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := setupFields{
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
		env:               env,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
