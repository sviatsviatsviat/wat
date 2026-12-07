package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/posttooluse"
)

// Context returns recovery guidance for PostToolUseFailure events.
func Context(text string) posttooluse.Output {
	return posttooluse.FailureContext(text)
}
