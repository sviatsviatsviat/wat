package setup

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type setupFields struct {
	additionalContext string
	env               map[string]string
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
