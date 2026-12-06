package teammateidle

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a teammateidle Hook returns, a event.ExitBlockOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.ExitBlockOutput

// Context returns a context-injection-only TeammateIdle result.
func Context(text string) event.ExitBlockOutput {
	return event.ContextExitBlock(event.TeammateIdle, text)
}

// Block prevents the teammate from going idle via Claude exit 2 and stderr.
// Prefer Block over WithContinue(false); continue:false stops the teammate.
func Block(reason string) event.ExitBlockOutput {
	return event.BlockExitBlock(event.TeammateIdle, reason)
}
