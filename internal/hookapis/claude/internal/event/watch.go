package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// MergeWatchFields takes the latest configured watch paths and environment
// variables, preserving warnings in wire field order.
func MergeWatchFields(leftPaths, rightPaths []string, leftEnv, rightEnv map[string]string, warnings []string) ([]string, map[string]string, []string) {
	paths, warn := common.TakeLastSlice("watchPaths", leftPaths, rightPaths)
	if warn != "" {
		warnings = append(warnings, warn)
	}
	env, warn := common.TakeLastMap("env", leftEnv, rightEnv)
	if warn != "" {
		warnings = append(warnings, warn)
	}
	return paths, env, warnings
}

// WatchOutput changes the dynamic watch list and session environment for E. A
// nil value has no effect.
type WatchOutput[E common.Event] interface {
	common.Output
	// WithWatchPaths replaces the dynamic FileChanged watch list.
	WithWatchPaths(paths []string) WatchOutput[E]
	// WithEnv sets session environment variables written to CLAUDE_ENV_FILE.
	WithEnv(env map[string]string) WatchOutput[E]
	CommonSetters[watchOutputFields[E], WatchOutput[E]]
}

// NewWatchOutput returns an empty response for E. writeEnv is required and
// persists configured variables when the response is encoded.
func NewWatchOutput[E common.Event](writeEnv func(map[string]string) error) WatchOutput[E] {
	return watchOutputFields[E]{writeEnv: writeEnv}.WithCommon(Common{})
}
