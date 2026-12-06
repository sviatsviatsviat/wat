package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Results is the hook-scoped response builder for this event.
type Results interface {
	// Context returns a context-injection-only SubagentStart result.
	Context(text string) event.CommonOutput
	isResults()
}

type results struct{}

func (results) isResults() {}

// Context returns a context-injection-only SubagentStart result.
func (results) Context(text string) event.CommonOutput {
	return event.ContextOutput(event.SubagentStart, text)
}
