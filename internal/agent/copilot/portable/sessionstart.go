package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portablesessionstart "github.com/sviatsviatsviat/wat/internal/portable/sessionstart"
)

// MapSessionStart returns the portable event for the native SessionStart event e, never nil.
func MapSessionStart(e sessionstart.Event) *portablesessionstart.Event {
	return &portablesessionstart.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Source: e.Source, InitialPrompt: e.InitialPrompt()},
	}
}

// SessionStartOutput maps a portable SessionStart result to the native
// SessionStart output.
func SessionStartOutput(r *portablesessionstart.Result) (sessionstart.Output, error) {
	return sessionstart.Context(r.Context), nil
}

// SessionStart returns the hook of the portable SessionStart event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func SessionStart(run portablesessionstart.Run) module.Hook {
	return sessionstart.Hook{Run: adapt.Emit(MapSessionStart, SessionStartOutput, run)}
}
