package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/event"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env event.Envelope, target hooks.Target) model.Envelope {
	return model.NewEnvelope(event.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}
