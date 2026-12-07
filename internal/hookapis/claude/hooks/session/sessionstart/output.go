package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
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
