package subagentstart

import "github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"

// Output is the response for SubagentStart events.
// Construct via Results builders. A nil value is a no-op.
type Output = event.ContextOutput

// Results is the hook-scoped response builder supplied to handlers by registration.
type Results interface {
	// Context returns a context-injection-only SubagentStart result.
	Context(text string) Output
	// Noop returns an empty response (silent stdout). Prefer nil from handlers when not chaining With*.
	Noop() Output
	isResults()
}

type results struct{}

func (results) isResults() {}

// Context returns a context-injection-only SubagentStart result.
func (results) Context(text string) Output {
	return event.ContextResult(text)
}

// Noop returns an empty response (silent stdout).
func (results) Noop() Output {
	return event.ContextResult("")
}
