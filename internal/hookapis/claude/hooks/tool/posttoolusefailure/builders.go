package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttooluse"
)

// Output is the response a posttoolusefailure Hook returns, a posttooluse.Output.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = posttooluse.Output

// Context returns recovery guidance for PostToolUseFailure events.
func Context(text string) posttooluse.Output {
	return posttooluse.FailureContext(text)
}

// Block returns a decision:"block" result with an agent-facing reason.
// The tool already failed; Claude feeds the reason next to the failure.
// Encodes with SuccessExit; Claude processes JSON only on exit 0.
func Block(reason string) posttooluse.Output {
	return posttooluse.FailureBlock(reason)
}
