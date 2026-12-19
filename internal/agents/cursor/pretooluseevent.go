package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// PreToolUseEvent is the preToolUse hook event.
type PreToolUseEvent struct {
	Envelope
	ToolFields
}

const preToolUseEventName = "preToolUse"

// PreToolUseTarget is the target of the preToolUse hook event.
func PreToolUseTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: preToolUseEventName}
}
