package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type watchOutput[E common.Event] struct {
	CommonState[watchOutput[E], watchOutputFields[E], WatchOutput[E]]
}

// IsZero reports whether this hook response is empty.
func (o watchOutput[E]) IsZero() bool {
	return o.Common.IsZero() && o.Fields.watchPaths == nil && len(o.Fields.env) == 0
}

// WithWatchPaths replaces the dynamic FileChanged watch list.
// A nil or empty slice clears the dynamic watch list (encoded as []).
func (o watchOutput[E]) WithWatchPaths(paths []string) WatchOutput[E] {
	o.Fields.watchPaths = append([]string{}, paths...)
	return o
}

// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
func (o watchOutput[E]) WithEnv(env map[string]string) WatchOutput[E] {
	o.Fields.env = env
	return o
}
