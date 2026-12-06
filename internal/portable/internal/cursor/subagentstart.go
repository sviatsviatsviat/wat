package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e subagentstart.Event) *model.SubagentStartEvent {
	return &model.SubagentStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{ID: e.SubagentID, Type: e.SubagentType, Task: e.Task},
	}
}
