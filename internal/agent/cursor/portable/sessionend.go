package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portablesessionend "github.com/sviatsviatsviat/wat/internal/portable/sessionend"
)

// MapSessionEnd returns the portable event for the native SessionEnd event e, never nil.
func MapSessionEnd(e sessionend.Event) *portablesessionend.Event {
	return &portablesessionend.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Reason: e.Reason, Background: e.IsBackgroundAgent},
	}
}

// SessionEnd returns the hook of the portable SessionEnd event for Cursor, one native hook per
// native event it covers. A nil run makes every invocation fail.
func SessionEnd(run portablesessionend.Run) module.Hook {
	r := adapt.Lift(run)
	return sessionend.Hook{Run: adapt.Observe(MapSessionEnd, r)}
}
