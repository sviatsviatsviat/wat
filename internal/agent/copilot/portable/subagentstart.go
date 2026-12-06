package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portablesubagentstart "github.com/sviatsviatsviat/wat/internal/portable/subagentstart"
)

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e subagentstart.Event) *portablesubagentstart.Event {
	return &portablesubagentstart.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			Type:    e.Name(),
			Task:    e.DisplayName(),
			Summary: e.AgentDescription,
		},
	}
}

// SubagentStart returns the hook of the portable SubagentStart event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func SubagentStart(run portablesubagentstart.Run) module.Hook {
	r := adapt.Lift(run)
	return subagentstart.Hook{Run: adapt.Silent[subagentstart.Output](MapSubagentStart, r)}
}
