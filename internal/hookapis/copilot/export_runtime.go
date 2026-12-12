package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

// Dialect is the name of the GitHub Copilot agent in --agent flags, targets and
// installed commands.
const Dialect = runtime.Dialect

// Envelope holds fields shared by every GitHub Copilot hook event payload. Only
// PascalCase event names with snake_case fields, including hook_event_name, are
// read: https://docs.github.com/en/copilot/reference/hooks-reference
type Envelope = event.Envelope

// FailClosedExit is the exit code a runner uses to make Copilot deny when the
// runner itself fails (1; Copilot treats exit 2 as a warning that lets the
// operation proceed).
const FailClosedExit = event.FailClosedExit
