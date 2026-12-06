package filechanged

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Output is the FileChanged response. Build it with WatchPaths or Noop. A nil output is a no-op.
type Output = event.WatchOutput[Event]
