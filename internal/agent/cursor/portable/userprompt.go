package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portableuserprompt "github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

// MapBeforeSubmitPrompt returns the portable event for the native BeforeSubmitPrompt event e, never nil.
func MapBeforeSubmitPrompt(e beforesubmitprompt.Event) *portableuserprompt.Event {
	return &portableuserprompt.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

// UserPrompt returns the hook of the portable UserPrompt event for Cursor, one native hook per
// native event it covers. A nil run makes every invocation fail.
func UserPrompt(run portableuserprompt.Run) module.Hook {
	r := adapt.Lift(run)
	return beforesubmitprompt.Hook{Run: adapt.Silent[beforesubmitprompt.Output](MapBeforeSubmitPrompt, r)}
}
