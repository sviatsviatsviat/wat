package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapSessionStart returns the portable event for the native SessionStart event e, never nil.
func MapSessionStart(e sessionstart.Event) *model.SessionStartEvent {
	return &model.SessionStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Source: e.Source, InitialPrompt: e.InitialPrompt()},
	}
}
