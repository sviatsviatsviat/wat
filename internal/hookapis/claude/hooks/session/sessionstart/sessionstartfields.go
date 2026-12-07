package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type sessionStartFields struct {
	additionalContext  string
	initialUserMessage string
	sessionTitle       string
	watchPaths         []string
	reloadSkills       bool
	env                map[string]string
}

func (f sessionStartFields) encodeInto(top, hso map[string]any) {
	event.ApplyAdditionalContext(hso, f.additionalContext)
	if f.sessionTitle != "" {
		hso["sessionTitle"] = f.sessionTitle
	}
	if f.initialUserMessage != "" {
		hso["initialUserMessage"] = f.initialUserMessage
	}
	if len(f.watchPaths) > 0 {
		hso["watchPaths"] = f.watchPaths
	}
	if f.reloadSkills {
		hso["reloadSkills"] = true
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
// WithEnv appends export lines to CLAUDE_ENV_FILE when that env var is set.
func (f sessionStartFields) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalEnvOutput(hookEventName, common, f.encodeInto, f.env, runtime.WriteSessionEnv)
}

// WithCommon rebuilds the response with replacement common fields.
func (f sessionStartFields) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f sessionStartFields) MergeFields(b sessionStartFields, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	initialUserMessage, w := common.TakeLastString("initialUserMessage", f.initialUserMessage, b.initialUserMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	sessionTitle, w := common.TakeLastString("sessionTitle", f.sessionTitle, b.sessionTitle)
	if w != "" {
		warnings = append(warnings, w)
	}
	watchPaths, env, warnings := event.MergeWatchFields(f.watchPaths, b.watchPaths, f.env, b.env, warnings)
	merged := sessionStartFields{
		additionalContext:  common.JoinContextStrings(f.additionalContext, b.additionalContext),
		initialUserMessage: initialUserMessage,
		sessionTitle:       sessionTitle,
		watchPaths:         watchPaths,
		reloadSkills:       f.reloadSkills || b.reloadSkills,
		env:                env,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
