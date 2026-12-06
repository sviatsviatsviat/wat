package taskcreated

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a taskcreated Hook returns, a event.ExitBlockOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.ExitBlockOutput

// Context returns a context-injection-only TaskCreated result.
func Context(text string) event.ExitBlockOutput {
	return event.ContextExitBlock(event.TaskCreated, text)
}

// Block rolls back task creation via Claude exit 2 and stderr reason.
// Prefer Block over WithContinue(false); continue:false stops the teammate.
func Block(reason string) event.ExitBlockOutput {
	return event.BlockExitBlock(event.TaskCreated, reason)
}
