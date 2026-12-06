package filechanged

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
)

// WatchPaths returns a result that replaces the dynamic FileChanged watch list.
func WatchPaths(paths []string) Output {
	return Noop().WithWatchPaths(paths)
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return event.NewWatchOutput[Event](runtime.WriteSessionEnv)
}
