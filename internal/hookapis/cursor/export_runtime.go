package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

// Dialect is the name of the Cursor agent in --agent flags, targets and
// installed commands.
const Dialect = runtime.Dialect

// Envelope holds fields shared by every Cursor hook event payload, which must
// include hook_event_name.
type Envelope = event.Envelope

// FailClosedExit is the exit code a runner uses to make Cursor deny when the
// runner itself fails (2; exit 1 is fail-open).
const FailClosedExit = event.FailClosedExit
