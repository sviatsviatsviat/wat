package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portableprecompact "github.com/sviatsviatsviat/wat/internal/portable/precompact"
)

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e precompact.Event) *portableprecompact.Event {
	return &portableprecompact.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Compact: &model.CompactInfo{
			Trigger:            e.Trigger,
			CustomInstructions: e.Instructions(),
		},
	}
}

// PreCompact returns the hook of the portable PreCompact event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PreCompact(run portableprecompact.Run) module.Hook {
	r := adapt.Lift(run)
	return precompact.Hook{Run: adapt.Observe(MapPreCompact, r)}
}
