package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portableuserprompt "github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

// MapUserPromptSubmitted returns the portable event for the native UserPromptSubmitted event e, never nil.
func MapUserPromptSubmitted(e userpromptsubmitted.Event) *portableuserprompt.Event {
	return &portableuserprompt.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

// UserPrompt returns the hook of the portable UserPrompt event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func UserPrompt(run portableuserprompt.Run) module.Hook {
	r := adapt.Lift(run)
	return userpromptsubmitted.Hook{Run: adapt.Observe(MapUserPromptSubmitted, r)}
}
