package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, target hooks.Target) model.Envelope {
	return model.NewEnvelope(event.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}
