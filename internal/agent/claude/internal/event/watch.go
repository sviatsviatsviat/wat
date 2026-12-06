package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// MergeWatchFields takes the latest configured watch paths and environment
// variables, preserving warnings in wire field order.
func MergeWatchFields(leftPaths, rightPaths []string, leftEnv, rightEnv map[string]string, warnings []string) ([]string, map[string]string, []string) {
	paths, warn := hookkit.TakeLastSlice("watchPaths", leftPaths, rightPaths)
	if warn != "" {
		warnings = append(warnings, warn)
	}
	env, warn := hookkit.TakeLastMap("env", leftEnv, rightEnv)
	if warn != "" {
		warnings = append(warnings, warn)
	}
	return paths, env, warnings
}

// WatchOutput changes the dynamic watch list and session environment for E. A
// nil value has no effect.
type WatchOutput[E hookkit.Event] interface {
	hookkit.Output
	// WithWatchPaths replaces the dynamic FileChanged watch list.
	WithWatchPaths(paths []string) WatchOutput[E]
	// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
	WithEnv(env map[string]string) WatchOutput[E]
	CommonSetters[watchOutputFields[E], WatchOutput[E]]
}

type watchOutput[E hookkit.Event] struct {
	CommonState[watchOutput[E], watchOutputFields[E], WatchOutput[E]]
}

type watchOutputFields[E hookkit.Event] struct {
	watchPaths []string
	env        map[string]string
	writeEnv   func(map[string]string) error
}

// NewWatchOutput returns an empty response for E. writeEnv is required and
// persists configured variables when the response is encoded.
func NewWatchOutput[E hookkit.Event](writeEnv func(map[string]string) error) WatchOutput[E] {
	return watchOutputFields[E]{writeEnv: writeEnv}.WithCommon(Common{})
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

func (f watchOutputFields[E]) encodeInto(top, hso map[string]any) {
	if f.watchPaths != nil {
		hso["watchPaths"] = f.watchPaths
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
// WithEnv appends export lines to CLAUDE_ENV_FILE when that env var is set.
func (f watchOutputFields[E]) EncodeCommon(common Common) ([]byte, int, error) {
	var native E
	return MarshalEnvOutput(native.EventName(), common, f.encodeInto, f.env, f.writeEnv)
}

// WithCommon rebuilds the response with replacement common fields.
func (f watchOutputFields[E]) WithCommon(common Common) WatchOutput[E] {
	return NewResponse[watchOutput[E]](common, f)
}

// MergeFields folds the response fields for this event.
func (f watchOutputFields[E]) MergeFields(b watchOutputFields[E], mergedCommon Common, warnings []string) (hookkit.Output, []string, error) {
	watchPaths, env, warnings := MergeWatchFields(f.watchPaths, b.watchPaths, f.env, b.env, warnings)
	merged := watchOutputFields[E]{
		watchPaths: watchPaths,
		env:        env,
		writeEnv:   f.writeEnv,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
