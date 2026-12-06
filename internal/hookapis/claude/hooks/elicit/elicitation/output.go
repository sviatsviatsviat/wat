package elicitation

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Output is the Elicitation response. Build it with Accept, Decline, or Cancel. A nil output is a no-op.
type Output = event.ElicitationOutput[Event]
