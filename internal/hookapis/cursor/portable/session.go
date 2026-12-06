package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portableprecompact "github.com/sviatsviatsviat/wat/internal/hookapis/portable/precompact"
	portablesessionstart "github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/userprompt"
)

func mapSessionEnd(e sessionend.Event) (model.Envelope, string, bool) {
	return envelope(e.Envelope, e.EventName()), e.Reason, e.IsBackgroundAgent
}

// MapSessionStart returns the portable event for the native SessionStart event e, never nil.
func MapSessionStart(e sessionstart.Event) *portablesessionstart.Event {
	return portablesessionstart.FromLifecycle(envelope(e.Envelope, e.EventName()), model.Lifecycle{Model: e.Model, Background: e.IsBackgroundAgent})
}

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e precompact.Event) *portableprecompact.Event {
	return portableprecompact.FromCompact(envelope(e.Envelope, e.EventName()), model.CompactInfo{Trigger: e.Trigger})
}

// MapBeforeSubmitPrompt returns the portable event for the native BeforeSubmitPrompt event e, never nil.
func MapBeforeSubmitPrompt(e beforesubmitprompt.Event) *userprompt.Event {
	return userprompt.FromPrompt(envelope(e.Envelope, e.EventName()), e.Prompt)
}
