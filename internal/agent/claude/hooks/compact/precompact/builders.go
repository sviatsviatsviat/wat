package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a precompact Hook returns, a event.DecisionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.DecisionOutput

// Context returns a context-injection-only PreCompact result.
func Context(text string) event.DecisionOutput {
	return event.ContextDecision(event.PreCompact, text)
}

// Block returns a decision:"block" result that prevents compaction.
// Encodes with SuccessExit; Claude processes JSON only on exit 0.
func Block(reason string) event.DecisionOutput {
	return event.BlockDecision(event.PreCompact, reason)
}
