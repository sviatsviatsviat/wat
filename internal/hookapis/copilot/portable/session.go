package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portableprecompact "github.com/sviatsviatsviat/wat/internal/hookapis/portable/precompact"
	portablesessionstart "github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/userprompt"
)

// MapSessionStart returns the portable event for the native SessionStart event e, never nil.
func MapSessionStart(e sessionstart.Event) *portablesessionstart.Event {
	return portablesessionstart.FromLifecycle(envelope(e.Envelope, e.EventName()), model.Lifecycle{Source: e.Source, InitialPrompt: e.InitialPrompt()})
}

func mapSessionEnd(e sessionend.Event) (model.Envelope, string, bool) {
	return envelope(e.Envelope, e.EventName()), e.Reason, false
}

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e precompact.Event) *portableprecompact.Event {
	return portableprecompact.FromCompact(envelope(e.Envelope, e.EventName()), model.CompactInfo{Trigger: e.Trigger, CustomInstructions: e.Instructions()})
}

// MapUserPromptSubmitted returns the portable event for the native UserPromptSubmitted event e, never nil.
func MapUserPromptSubmitted(e userpromptsubmitted.Event) *userprompt.Event {
	return userprompt.FromPrompt(envelope(e.Envelope, e.EventName()), e.Prompt)
}
