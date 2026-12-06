package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portableuserprompt "github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

// MapUserPromptSubmit returns the portable event for the native UserPromptSubmit event e, never nil.
func MapUserPromptSubmit(e userpromptsubmit.Event) *portableuserprompt.Event {
	return &portableuserprompt.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

// UserPrompt returns the hook of the portable UserPrompt event for Claude Code, one native hook per
// native event it covers. A nil run makes every invocation fail.
func UserPrompt(run portableuserprompt.Run) module.Hook {
	r := adapt.Lift(run)
	return userpromptsubmit.Hook{Run: adapt.Silent[userpromptsubmit.Output](MapUserPromptSubmit, r)}
}
