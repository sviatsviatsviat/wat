package userpromptsubmit

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Context returns a non-blocking context-injection result.
func Context(text string) Output {
	return promptResponse{DecisionFields: event.DecisionFields{Context: text}}.WithCommon(event.Common{})
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return promptResponse{DecisionFields: event.DecisionFields{Block: true, Reason: reason}}.WithCommon(event.Common{})
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}
