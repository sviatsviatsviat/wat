package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e precompact.Event) *model.PreCompactEvent {
	return &model.PreCompactEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Compact: &model.CompactInfo{
			Trigger:            e.Trigger,
			CustomInstructions: e.Instructions(),
		},
	}
}
