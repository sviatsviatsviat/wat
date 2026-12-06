package posttoolbatch

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a posttoolbatch Hook returns, a event.DecisionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.DecisionOutput

// Context returns a context-injection-only PostToolBatch result.
func Context(text string) event.DecisionOutput {
	return event.ContextDecision(event.PostToolBatch, text)
}

// Block returns a decision:"block" result that stops the agentic loop.
// Encodes with SuccessExit; Claude processes JSON only on exit 0.
func Block(reason string) event.DecisionOutput {
	return event.BlockDecision(event.PostToolBatch, reason)
}
