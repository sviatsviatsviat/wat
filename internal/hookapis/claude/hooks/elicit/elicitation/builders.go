package elicitation

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Accept returns an accept action result.
func Accept() Output {
	return event.ElicitationAction[Event]("accept", false)
}

// Decline returns a decline action result.
func Decline() Output {
	return event.ElicitationAction[Event]("decline", false)
}

// Cancel returns a cancel action result.
func Cancel() Output {
	return event.ElicitationAction[Event]("cancel", false)
}
