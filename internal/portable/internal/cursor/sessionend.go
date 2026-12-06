package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapSessionEnd returns the portable event for the native SessionEnd event e, never nil.
func MapSessionEnd(e sessionend.Event) *model.SessionEndEvent {
	return &model.SessionEndEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Reason: e.Reason, Background: e.IsBackgroundAgent},
	}
}
