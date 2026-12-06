package elicitationresult

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Accept returns an accept action result.
func Accept() Output {
	return event.ElicitationAction[Event]("accept", true)
}

// Decline returns a decline action result that blocks the response.
func Decline() Output {
	return event.ElicitationAction[Event]("decline", true)
}

// Cancel returns a cancel action result.
func Cancel() Output {
	return event.ElicitationAction[Event]("cancel", true)
}
