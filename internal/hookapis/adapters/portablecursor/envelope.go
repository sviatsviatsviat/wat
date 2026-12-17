package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, target hooks.Target) model.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return model.NewEnvelope(event.Dialect, target.Event, session, env.Cwd, transcript)
}
