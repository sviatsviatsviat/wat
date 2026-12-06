package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for SessionStart events.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	// WithInitialUserMessage sets the initial user message.
	WithInitialUserMessage(msg string) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	// WithSessionTitle sets the session title.
	WithSessionTitle(title string) Output
	// WithWatchPaths registers filesystem watch paths.
	WithWatchPaths(paths []string) Output
	// WithReloadSkills reloads skills when true.
	WithReloadSkills(v bool) Output
	// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
	WithEnv(env map[string]string) Output
	event.CommonSetters[sessionStartFields, Output]
}

type output struct {
	event.CommonState[output, sessionStartFields, Output]
}

type sessionStartFields struct {
	additionalContext  string
	initialUserMessage string
	sessionTitle       string
	watchPaths         []string
	reloadSkills       bool
	env                map[string]string
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.additionalContext == "" && o.Fields.initialUserMessage == "" &&
		o.Fields.sessionTitle == "" && len(o.Fields.watchPaths) == 0 && !o.Fields.reloadSkills && len(o.Fields.env) == 0
}

// WithInitialUserMessage sets the initial user message.
func (o output) WithInitialUserMessage(msg string) Output {
	o.Fields.initialUserMessage = msg
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

// WithSessionTitle sets the session title.
func (o output) WithSessionTitle(title string) Output {
	o.Fields.sessionTitle = title
	return o
}

// WithWatchPaths registers filesystem watch paths.
func (o output) WithWatchPaths(paths []string) Output {
	o.Fields.watchPaths = paths
	return o
}

// WithReloadSkills reloads skills when true.
func (o output) WithReloadSkills(v bool) Output {
	o.Fields.reloadSkills = v
	return o
}

// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
func (o output) WithEnv(env map[string]string) Output {
	o.Fields.env = env
	return o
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
