package claude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
)

// Dialect is the name of the Claude Code agent in --agent flags, targets and
// installed commands.
const Dialect = runtime.Dialect

// FailClosedExit is the exit code a runner uses to make Claude deny when the
// runner itself fails (2, a blocking error; exit 1 is non-blocking).
const FailClosedExit = event.FailClosedExit
