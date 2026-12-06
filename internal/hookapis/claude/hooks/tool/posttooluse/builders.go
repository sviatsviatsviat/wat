package posttooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Context returns a context-injection-only PostToolUse result.
func Context(text string) Output {
	return toolResponse{DecisionFields: event.DecisionFields{EventName: hookEventName, Context: text}}.WithCommon(event.Common{})
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return toolResponse{DecisionFields: event.DecisionFields{EventName: hookEventName, Block: true, Reason: reason}}.WithCommon(event.Common{})
}

// FailureContext returns a PostToolUseFailure-stamped context result.
func FailureContext(text string) Output {
	return toolResponse{DecisionFields: event.DecisionFields{EventName: postToolUseFailureName, Context: text}}.WithCommon(event.Common{})
}

// FailureBlock returns a PostToolUseFailure-stamped block result.
func FailureBlock(reason string) Output {
	return toolResponse{DecisionFields: event.DecisionFields{EventName: postToolUseFailureName, Block: true, Reason: reason}}.WithCommon(event.Common{})
}
