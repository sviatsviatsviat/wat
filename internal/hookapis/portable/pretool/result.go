package pretool

import "github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"

// Ask returns a Result that asks the user, with reason, to consent. Cursor does
// not enforce it on preToolUse and denies on beforeReadFile; Copilot cloud
// agent denies.
func Ask(reason string) *Result { return &Result{Reason: reason} }

// Result tells the agent the user must consent to a tool call; build it with
// Ask. Nil means no opinion.
type Result struct {
	adapt.Unsent
	// Reason is the explanation shown with the question.
	Reason string
}
