package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Context returns a context-injection-only PostToolUse result.
func Context(text string) Output {
	return output{eventName: event.PostToolUse, additionalContext: text}
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return output{eventName: event.PostToolUse, block: true, reason: reason}
}

// FailureContext returns a PostToolUseFailure-stamped context result.
func FailureContext(text string) Output {
	return output{eventName: event.PostToolUseFailure, additionalContext: text}
}

// FailureBlock returns a PostToolUseFailure-stamped block result.
func FailureBlock(reason string) Output {
	return output{eventName: event.PostToolUseFailure, block: true, reason: reason}
}
